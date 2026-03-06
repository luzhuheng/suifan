package core

import (
	"anime-rss-downloader/app/models"
	"fmt"
	"net/url"
	"strings"
	"sync"
	"time"

	"gorm.io/gorm"
)

type AutoDownloader struct {
	db              *gorm.DB
	downloadManager *DownloadManager
	rssService      *RSSService
	stopChan        chan struct{}
	wg              sync.WaitGroup
	mu              sync.Mutex
	isRunning       bool
}

func NewAutoDownloader(db *gorm.DB, dm *DownloadManager) *AutoDownloader {
	return &AutoDownloader{
		db:              db,
		downloadManager: dm,
		rssService:      NewRSSService(), // Reuse existing service or create new
		stopChan:        make(chan struct{}),
	}
}

// Start starts the scheduler: runs immediately, then every hour
func (ad *AutoDownloader) Start() {
	ad.mu.Lock()
	if ad.isRunning {
		ad.mu.Unlock()
		return
	}
	ad.isRunning = true
	ad.mu.Unlock()

	ad.wg.Add(1)
	go func() {
		defer ad.wg.Done()

		// Run immediately on startup
		fmt.Println("[AutoDownloader] Starting initial check...")
		ad.CheckAll()

		ticker := time.NewTicker(1 * time.Hour)
		defer ticker.Stop()

		for {
			select {
			case <-ticker.C:
				fmt.Println("[AutoDownloader] Starting scheduled check...")
				ad.CheckAll()
			case <-ad.stopChan:
				fmt.Println("[AutoDownloader] Stopping scheduler...")
				return
			}
		}
	}()
}

// Stop stops the scheduler
func (ad *AutoDownloader) Stop() {
	ad.mu.Lock()
	if !ad.isRunning {
		ad.mu.Unlock()
		return
	}
	ad.isRunning = false
	ad.mu.Unlock()

	close(ad.stopChan)
	ad.wg.Wait()
}

// AddTask adds a new auto download task
func (ad *AutoDownloader) AddTask(rssLink string) error {
	task := models.AutoDownloadTask{
		RSSLink: rssLink,
	}
	// Check if exists
	var count int64
	ad.db.Model(&models.AutoDownloadTask{}).Where("rss_link = ?", rssLink).Count(&count)
	if count > 0 {
		return fmt.Errorf("task already exists")
	}

	if err := ad.db.Create(&task).Error; err != nil {
		return err
	}

	// Trigger immediate check for the new task
	go func() {
		fmt.Printf("[AutoDownloader] Triggering immediate check for new task: %s\n", rssLink)
		// Ensure task has IsActive set if processTask relies on it (though currently it doesn't seems to)
		task.IsActive = true
		ad.processTask(task)
	}()

	return nil
}

// HasTask checks if an auto download task exists
func (ad *AutoDownloader) HasTask(rssLink string) bool {
	var count int64
	ad.db.Model(&models.AutoDownloadTask{}).Where("rss_link = ?", rssLink).Count(&count)
	return count > 0
}

// RemoveTask removes an auto download task
func (ad *AutoDownloader) RemoveTask(rssLink string) error {
	var count int64
	ad.db.Model(&models.AutoDownloadTask{}).Where("rss_link = ?", rssLink).Count(&count)
	if count == 0 {
		return fmt.Errorf("task not found")
	}

	// Use Unscoped to hard delete to avoid unique constraint issues on re-add
	return ad.db.Unscoped().Where("rss_link = ?", rssLink).Delete(&models.AutoDownloadTask{}).Error
}

func (ad *AutoDownloader) ListTasks() ([]models.AutoDownloadTask, error) {
	var tasks []models.AutoDownloadTask
	if err := ad.db.Order("created_at desc").Find(&tasks).Error; err != nil {
		return nil, err
	}
	return tasks, nil
}

// CheckAll checks all tasks
func (ad *AutoDownloader) CheckAll() {
	var tasks []models.AutoDownloadTask
	if err := ad.db.Find(&tasks).Error; err != nil {
		fmt.Printf("[AutoDownloader] Failed to fetch tasks: %v\n", err)
		return
	}

	for _, task := range tasks {
		if !task.IsActive {
			continue
		}
		ad.processTask(task)
	}
}

func (ad *AutoDownloader) processTask(task models.AutoDownloadTask) {
	// 1. Construct URL
	// User said: partial link like /Bangumi?bangumiId=3870&subgroupid=1236
	// Prefix: https://mikanime.tv/RSS
	fullURL := "https://mikanime.tv/RSS" + task.RSSLink

	// 2. Fetch RSS
	_, episodes, err := ad.rssService.Fetch(fullURL)
	if err != nil {
		fmt.Printf("[AutoDownloader] Failed to fetch RSS for %s: %v\n", task.RSSLink, err)
		return
	}

	// 3. Get BangumiID to find AnimeInfo
	bangumiID := extractBangumiID(task.RSSLink)
	if bangumiID == "" {
		fmt.Printf("[AutoDownloader] Could not extract bangumiId from %s\n", task.RSSLink)
		return
	}

	var animeInfo models.AnimeInfo
	if err := ad.db.Where("bangumi_id = ?", bangumiID).First(&animeInfo).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			fmt.Printf("[AutoDownloader] No AnimeInfo found for bangumiId %s, skipping filter\n", bangumiID)
			// If no info, maybe we shouldn't download anything automatically to be safe?
			// Or download everything? The user said "filter using anime_infos table".
			// If table has no record, we can't filter.
			// Assumption: If no info, do not download.
			return
		}
		fmt.Printf("[AutoDownloader] Error fetching AnimeInfo: %v\n", err)
		return
	}

	// 4. Filter and Add
	for _, ep := range episodes {
		// Filter by keywords
		if !matchKeywords(ep.Title, animeInfo.IncludeKeywords, animeInfo.ExcludeKeywords) {
			continue
		}

		// Check if already downloaded
		// Check download_tasks table for MagnetLink == ep.Link (which is enclosure url)
		var count int64
		// Note: RSSService.Fetch puts enclosure url into ep.Link
		ad.db.Model(&models.DownloadTask{}).Where("magnet_link = ?", ep.Link).Count(&count)
		if count > 0 {
			continue
		}

		// Add to downloader
		fmt.Printf("[AutoDownloader] Adding new download: %s\n", ep.Title)
		// Use RSSLink as the source reference
		err := ad.downloadManager.AddDownload(ep.Link, task.RSSLink, animeInfo.Title)
		if err != nil {
			fmt.Printf("[AutoDownloader] Failed to add download %s: %v\n", ep.Title, err)
		}
	}
}

func extractBangumiID(rssLink string) string {
	// Parse query params
	// rssLink is like /Bangumi?bangumiId=3870&subgroupid=1236
	// We need to handle the leading / and parse the URL

	// Prepend a dummy host to parse correctly
	u, err := url.Parse("http://dummy" + rssLink)
	if err != nil {
		return ""
	}
	return u.Query().Get("bangumiId")
}

func matchKeywords(title string, include, exclude string) bool {
	// Exclude first
	if exclude != "" {
		// User didn't specify separator. Usually space or | or comma.
		// Let's assume standard logic: if any exclude keyword is present, return false.
		// I'll try to split by common separators.
		// Actually, standard is often space-separated for "AND" or "OR"?
		// Mikan usually uses space for AND in search.
		// But here it's custom filtering.
		// Let's assume comma or pipe.
		// I'll use a simple "contains" check for now, or split by common delimiters.
		// Let's assume they are separated by space or comma.

		// For robustness, let's treat the whole string as a set of keywords if no obvious separator.
		// But usually users put "720p" "BIG5" etc.
		// Let's stick to: split by space.

		for _, kw := range strings.Fields(exclude) {
			if strings.Contains(strings.ToLower(title), strings.ToLower(kw)) {
				return false
			}
		}
	}

	// Include
	if include != "" {
		// All include keywords must be present? Or Any?
		// Usually "Include" implies "Must have".
		// If multiple, is it AND or OR?
		// "1080p Simplified" -> usually AND.
		for _, kw := range strings.Fields(include) {
			if !strings.Contains(strings.ToLower(title), strings.ToLower(kw)) {
				return false
			}
		}
	}

	return true
}
