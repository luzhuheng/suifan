package core

import (
	"anime-rss-downloader/app/models"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/storage"
	"golang.org/x/time/rate"
	"gorm.io/gorm"
)

// DownloadInfo 用于前端展示
type DownloadInfo struct {
	InfoHash   string    `json:"infoHash"`
	Name       string    `json:"name"`
	Progress   float64   `json:"progress"`   // 0-100
	Speed      int64     `json:"speed"`      // bytes/s
	TotalSize  int64     `json:"totalSize"`  // bytes
	Downloaded int64     `json:"downloaded"` // bytes
	State      string    `json:"state"`      // metadata, downloading, paused, completed, seeding
	Peers      int       `json:"peers"`
	RSSLink    string    `json:"rssLink"`
	UploadSize int64     `json:"uploadSize"`
	CreatedAt  time.Time `json:"createdAt"`
}

type downloadTask struct {
	t             *torrent.Torrent
	lastBytes     int64
	speed         int64
	isPaused      bool
	pausedByLimit bool
	metadata      models.DownloadTask  // Cache DB model
	lastSync      *models.DownloadTask // Cache last synced state
}

type DownloadManager struct {
	client             *torrent.Client
	limiter            *rate.Limiter
	tasks              map[string]*downloadTask
	mu                 sync.RWMutex
	close              chan struct{}
	db                 *gorm.DB
	dataDir            string
	maxConcurrentTasks int
}

const defaultMaxEstablishedConns = 80

func NewDownloadManager(dataDir string) *DownloadManager {
	fmt.Println("[Downloader] Initializing DownloadManager...")
	cfg := torrent.NewDefaultClientConfig()
	dataDir = NormalizeDownloadPath(dataDir)
	_ = os.MkdirAll(dataDir, 0755)

	// Set client data dir (for .torrent.bolt.db) to ~/.suifan
	homeDir, err := os.UserHomeDir()
	if err == nil {
		appDir := filepath.Join(homeDir, ".suifan")
		if err := os.MkdirAll(appDir, 0755); err == nil {
			cfg.DataDir = appDir
			fmt.Printf("[Downloader] Client DataDir explicitly set to: %s\n", appDir)
		} else {
			fmt.Printf("[Downloader] Error creating app dir: %v. Using separate 'suifan_data' dir.\n", err)
			cfg.DataDir = "suifan_data"
		}
	} else {
		fmt.Printf("[Downloader] Error getting user home dir: %v. Using separate 'suifan_data' dir.\n", err)
		cfg.DataDir = "suifan_data"
	}

	// Ensure fallback dir exists if used
	if cfg.DataDir == "suifan_data" {
		_ = os.MkdirAll("suifan_data", 0755)
		fmt.Printf("[Downloader] Client DataDir fallback to: %s\n", cfg.DataDir)
	}

	cfg.NoUpload = true // 默认不上传
	cfg.ListenPort = 0  // 使用随机端口，避免冲突

	// 初始化下载限速器 (默认无限制)
	// Burst 设置为 1MB，避免过小的 burst 导致吞吐量受限
	l := rate.NewLimiter(rate.Inf, 1<<20)
	cfg.DownloadRateLimiter = l

	c, err := torrent.NewClient(cfg)
	if err != nil {
		fmt.Printf("创建 Torrent 客户端失败: %v\n", err)
		return nil
	}

	dm := &DownloadManager{
		client:  c,
		limiter: l,
		tasks:   make(map[string]*downloadTask),
		close:   make(chan struct{}),
		dataDir: dataDir,
	}

	// 启动监控协程
	go dm.monitor()

	fmt.Printf("[Downloader] DownloadManager initialized. DataDir: %s, DownloadDir: %s\n", cfg.DataDir, dataDir)

	return dm
}

func (dm *DownloadManager) SetDownloadDir(dir string) {
	normalized := NormalizeDownloadPath(dir)
	if err := os.MkdirAll(normalized, 0755); err != nil {
		fmt.Printf("[Downloader] Failed to create download directory %s: %v\n", normalized, err)
		return
	}
	dm.mu.Lock()
	dm.dataDir = normalized
	dm.mu.Unlock()
	fmt.Printf("[Downloader] Download directory updated to: %s\n", normalized)
}

func (dm *DownloadManager) getDownloadDir() string {
	dm.mu.RLock()
	defer dm.mu.RUnlock()
	return dm.dataDir
}

// 缓存 Trackers 列表和上次更新时间
var (
	cachedTrackers    []string
	lastTrackersFetch time.Time
	trackersMutex     sync.Mutex
)

// getBestTrackers 获取最佳 Trackers 列表
func getBestTrackers() []string {
	trackersMutex.Lock()
	defer trackersMutex.Unlock()

	// 如果缓存有效且未过期（例如 24 小时过期），直接返回缓存
	if len(cachedTrackers) > 0 && time.Since(lastTrackersFetch) < 24*time.Hour {
		return cachedTrackers
	}

	fmt.Println("[Downloader] Fetching best trackers list...")
	resp, err := http.Get("https://cf.trackerslist.com/best.txt")
	if err != nil {
		fmt.Printf("[Downloader] Failed to fetch trackers: %v\n", err)
		return cachedTrackers // 如果失败，返回旧缓存（如果有）
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Printf("[Downloader] Failed to read trackers response: %v\n", err)
		return cachedTrackers
	}

	lines := strings.Split(string(body), "\n")
	var trackers []string
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line != "" {
			trackers = append(trackers, line)
		}
	}

	if len(trackers) > 0 {
		cachedTrackers = trackers
		lastTrackersFetch = time.Now()
		fmt.Printf("[Downloader] Updated trackers list with %d trackers\n", len(trackers))
	}

	return cachedTrackers
}

func (dm *DownloadManager) monitor() {
	ticker := time.NewTicker(1 * time.Second)
	defer ticker.Stop()

	// DB update ticker (every 5 seconds)
	dbTicker := time.NewTicker(5 * time.Second)
	defer dbTicker.Stop()

	for {
		select {
		case <-dm.close:
			return
		case <-ticker.C:
			dm.mu.Lock()
			for _, task := range dm.tasks {
				// 获取当前已下载字节数
				// 注意：BytesCompleted() 返回已完成并通过校验的字节数
				// 如果要计算网络速度，应该用 ConnStats.BytesReadUsefulData
				stats := task.t.Stats()
				currentBytes := stats.ConnStats.BytesReadUsefulData.Int64()

				if task.lastBytes != 0 {
					task.speed = currentBytes - task.lastBytes
					if task.speed < 0 {
						task.speed = 0
					}
				}
				task.lastBytes = currentBytes
			}
			dm.enforceMaxConcurrentLocked()
			dm.mu.Unlock()

		case <-dbTicker.C:
			if dm.db == nil {
				continue
			}

			// 1. Snapshot tasks to avoid holding lock during DB update
			dm.mu.RLock()
			type updateItem struct {
				infoHash string
				task     *downloadTask
			}
			var updates []updateItem
			for hash, task := range dm.tasks {
				updates = append(updates, updateItem{infoHash: hash, task: task})
			}
			dm.mu.RUnlock()

			// 2. Process updates outside the lock
			for _, item := range updates {
				task := item.task
				infoHash := item.infoHash
				t := task.t

				if t == nil {
					continue
				}

				completed := t.BytesCompleted()
				total := t.Length()
				progress := 0.0
				if total > 0 {
					progress = 100.0 * float64(completed) / float64(total)
				}

				state := "downloading"
				if t.Info() == nil {
					state = "metadata"
				} else if completed == total && total > 0 {
					state = "completed"
				} else if task.isPaused || task.pausedByLimit {
					state = "paused"
				}

				// Check if update is needed (compare with last synced state)
				if task.lastSync != nil &&
					task.lastSync.Status == state &&
					task.lastSync.Downloaded == completed &&
					task.lastSync.TotalSize == total &&
					task.lastSync.Speed == task.speed &&
					task.lastSync.Name == t.Name() {
					continue
				}

				// Update DB
				err := dm.db.Model(&models.DownloadTask{}).Where("info_hash = ?", infoHash).Updates(map[string]interface{}{
					"status":      state,
					"progress":    progress,
					"downloaded":  completed,
					"total_size":  total,
					"speed":       task.speed,
					"name":        t.Name(),
					"upload_size": 0, // Not implementing upload yet as NoUpload is true
				}).Error

				if err == nil {
					// Update cache
					task.lastSync = &models.DownloadTask{
						Status:     state,
						Progress:   progress,
						Downloaded: completed,
						TotalSize:  total,
						Speed:      task.speed,
						Name:       t.Name(),
						UploadSize: 0,
					}
				}
			}
		}
	}
}

func (dm *DownloadManager) AddDownload(magnetLink, rssLink, animeTitle string) error {
	var spec *torrent.TorrentSpec
	var err error

	// Determine save directory
	saveDir := dm.getDownloadDir()
	if animeTitle != "" {
		safeTitle := sanitizePath(animeTitle)
		saveDir = filepath.Join(saveDir, safeTitle)
	}
	fmt.Printf("[Downloader] Download path: %s\n", saveDir)

	// Determine if it is a HTTP URL or Magnet Link
	if strings.HasPrefix(magnetLink, "http") {
		fmt.Printf("[Downloader] Adding torrent from URL: %s\n", magnetLink)

		// Download torrent file
		resp, err := http.Get(magnetLink)
		if err != nil {
			fmt.Printf("[Downloader] Failed to fetch torrent from URL: %v\n", err)
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			fmt.Printf("[Downloader] Failed to fetch torrent from URL: status code %d\n", resp.StatusCode)
			return fmt.Errorf("failed to fetch torrent: status code %d", resp.StatusCode)
		}

		// Create temp file
		tmpFile, err := os.CreateTemp("", "suifan-*.torrent")
		if err != nil {
			fmt.Printf("[Downloader] Failed to create temp file: %v\n", err)
			return err
		}
		defer os.Remove(tmpFile.Name()) // Clean up

		// Write content to temp file
		_, err = io.Copy(tmpFile, resp.Body)
		if err != nil {
			tmpFile.Close()
			fmt.Printf("[Downloader] Failed to write torrent to temp file: %v\n", err)
			return err
		}
		tmpFile.Close()

		// Load metainfo from file
		mi, err := metainfo.LoadFromFile(tmpFile.Name())
		if err != nil {
			return fmt.Errorf("failed to load metainfo: %v", err)
		}
		spec = torrent.TorrentSpecFromMetaInfo(mi)
	} else {
		// Assume Magnet Link
		fmt.Printf("[Downloader] Adding magnet link: %s\n", magnetLink)
		spec, err = torrent.TorrentSpecFromMagnetUri(magnetLink)
		if err != nil {
			// Fallback: Try to treat as magnet link if it looks like an infohash or just try anyway
			// But for now, just return error
			fmt.Printf("[Downloader] Failed to parse magnet link: %v\n", err)
			return err
		}
	}

	// Set custom storage path
	spec.Storage = dm.newTorrentStorage(saveDir)

	// Add to client
	t, _, err := dm.client.AddTorrentSpec(spec)
	if err != nil {
		fmt.Printf("[Downloader] Failed to add torrent: %v\n", err)
		return err
	}

	infoHash := t.InfoHash().HexString()
	fmt.Printf("[Downloader] Added torrent with InfoHash: %s\n", infoHash)

	var taskMetadata models.DownloadTask

	// Save to DB if initialized
	if dm.db != nil {
		var task models.DownloadTask
		err := dm.db.Unscoped().Where("info_hash = ?", infoHash).First(&task).Error
		if err == nil {
			task.DeletedAt = gorm.DeletedAt{}
			task.MagnetLink = magnetLink
			task.Status = "metadata"
			task.SavePath = saveDir
			task.Name = infoHash
			task.RSSLink = rssLink
			task.Progress = 0
			task.TotalSize = 0
			task.Downloaded = 0
			task.UploadSize = 0
			task.Speed = 0
			if saveErr := dm.db.Save(&task).Error; saveErr != nil {
				fmt.Printf("[Downloader] Failed to update task in DB for InfoHash: %s, err: %v\n", infoHash, saveErr)
			} else {
				fmt.Printf("[Downloader] Updated existing task in DB for InfoHash: %s\n", infoHash)
			}
		} else if err == gorm.ErrRecordNotFound {
			task = models.DownloadTask{
				InfoHash:   infoHash,
				MagnetLink: magnetLink,
				Status:     "metadata",
				SavePath:   saveDir,  // Use calculated saveDir
				Name:       infoHash, // Default name
				RSSLink:    rssLink,
			}
			if createErr := dm.db.Create(&task).Error; createErr != nil {
				fmt.Printf("[Downloader] Failed to create task in DB for InfoHash: %s, err: %v\n", infoHash, createErr)
			} else {
				fmt.Printf("[Downloader] Created new task in DB for InfoHash: %s\n", infoHash)
			}
		} else {
			fmt.Printf("[Downloader] Failed to query task in DB for InfoHash: %s, err: %v\n", infoHash, err)
		}
		taskMetadata = task
	} else {
		taskMetadata = models.DownloadTask{
			InfoHash:   infoHash,
			MagnetLink: magnetLink,
			RSSLink:    rssLink,
			SavePath:   saveDir,
		}
	}

	// 自动添加 Trackers
	go func() {
		trackers := getBestTrackers()
		if len(trackers) > 0 {
			// AddTrackers 需要 [][]string 格式
			var trackerList [][]string
			for _, tr := range trackers {
				if tr != "" {
					trackerList = append(trackerList, []string{tr})
				}
			}
			t.AddTrackers(trackerList)
			// 注意：在 goroutine 中，infoHash 是闭包变量，是安全的
			fmt.Printf("[Downloader] Added %d trackers to InfoHash: %s\n", len(trackerList), infoHash)
		}
	}()

	dm.mu.Lock()
	if _, exists := dm.tasks[infoHash]; !exists {
		dm.tasks[infoHash] = &downloadTask{
			t:        t,
			metadata: taskMetadata,
		}
		fmt.Printf("[Downloader] Task created for InfoHash: %s\n", infoHash)
	} else {
		fmt.Printf("[Downloader] Task already exists for InfoHash: %s\n", infoHash)
	}
	dm.enforceMaxConcurrentLocked()
	dm.mu.Unlock()

	go func() {
		fmt.Printf("[Downloader] Waiting for metadata for InfoHash: %s\n", infoHash)
		<-t.GotInfo()
		fmt.Printf("[Downloader] Metadata received for InfoHash: %s. Name: %s\n", infoHash, t.Name())
		t.DownloadAll()
		fmt.Printf("[Downloader] Started downloading all files for InfoHash: %s\n", infoHash)
	}()

	return nil
}

func (dm *DownloadManager) newTorrentStorage(saveDir string) storage.ClientImplCloser {
	return storage.NewFileOpts(storage.NewFileClientOpts{
		ClientBaseDir:   saveDir,
		PieceCompletion: storage.NewMapPieceCompletion(),
	})
}

func sanitizePath(name string) string {
	invalid := []string{"<", ">", ":", "\"", "/", "\\", "|", "?", "*"}
	for _, char := range invalid {
		name = strings.ReplaceAll(name, char, "_")
	}
	return strings.TrimSpace(name)
}

// GetTasksStatus 批量获取任务状态
func (dm *DownloadManager) GetTasksStatus(magnetLinks []string) map[string]string {
	statusMap := make(map[string]string)

	// 初始化为 "not_downloaded" (或者空字符串，由前端处理默认值)
	for _, link := range magnetLinks {
		statusMap[link] = "not_downloaded"
	}

	if dm.db == nil {
		return statusMap
	}

	var tasks []models.DownloadTask
	// 查询数据库中存在的任务
	// 注意：这里假设 magnet_link 字段完全匹配
	dm.db.Where("magnet_link IN ?", magnetLinks).Find(&tasks)

	for _, task := range tasks {
		statusMap[task.MagnetLink] = task.Status
	}

	return statusMap
}

// GetDownloads 获取所有下载任务的列表
func (dm *DownloadManager) GetDownloads() []DownloadInfo {
	// 1. 从数据库获取所有任务
	var dbTasks []models.DownloadTask
	if dm.db != nil {
		dm.db.Find(&dbTasks)
	}

	dm.mu.RLock()
	defer dm.mu.RUnlock()

	// 使用 map 合并结果，InfoHash 为 key
	downloadsMap := make(map[string]DownloadInfo)

	// 2. 先添加数据库中的任务
	for _, task := range dbTasks {
		downloadsMap[task.InfoHash] = DownloadInfo{
			InfoHash:   task.InfoHash,
			Name:       task.Name,
			Progress:   task.Progress,
			Speed:      task.Speed,
			TotalSize:  task.TotalSize,
			Downloaded: task.Downloaded,
			State:      task.Status,
			Peers:      0, // 离线任务没有 peers
			RSSLink:    task.RSSLink,
			UploadSize: task.UploadSize,
			CreatedAt:  task.CreatedAt,
		}
	}

	// 3. 用内存中的活跃任务覆盖/添加
	for infoHash, task := range dm.tasks {
		t := task.t
		stats := t.Stats()

		total := t.Length()
		completed := t.BytesCompleted()

		progress := 0.0
		if total > 0 {
			progress = 100.0 * float64(completed) / float64(total)
		}

		state := "downloading"
		if t.Info() == nil {
			state = "metadata"
		} else if completed == total && total > 0 {
			state = "completed"
		} else if task.isPaused || task.pausedByLimit {
			state = "paused"
		}

		name := t.Name()
		if name == "" {
			name = infoHash
		}

		downloadsMap[infoHash] = DownloadInfo{
			InfoHash:   infoHash,
			Name:       name,
			Progress:   progress,
			Speed:      task.speed,
			TotalSize:  total,
			Downloaded: completed,
			State:      state,
			Peers:      stats.ActivePeers,
			RSSLink:    task.metadata.RSSLink,
			UploadSize: stats.ConnStats.BytesWrittenData.Int64(),
			CreatedAt:  task.metadata.CreatedAt,
		}
	}

	// 4. 转换为切片
	list := make([]DownloadInfo, 0, len(downloadsMap))
	for _, info := range downloadsMap {
		list = append(list, info)
	}

	return list
}

// Delete 删除下载任务
func (dm *DownloadManager) Delete(infoHash string, deleteFiles bool) error {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	// 1. 获取任务信息（用于删除文件）
	var savePath string
	var name string

	// 尝试从内存获取
	task, exists := dm.tasks[infoHash]
	if exists {
		// 从 Torrent 客户端移除
		if task.t != nil {
			name = task.t.Name()
			task.t.Drop()
		}
		if name == "" {
			name = task.metadata.Name
		}
		savePath = task.metadata.SavePath

		// 从内存映射中移除
		delete(dm.tasks, infoHash)
	}

	// 尝试从数据库获取并删除
	if dm.db != nil {
		var dbTask models.DownloadTask
		if err := dm.db.Where("info_hash = ?", infoHash).First(&dbTask).Error; err == nil {
			if savePath == "" {
				savePath = dbTask.SavePath
			}
			if name == "" {
				name = dbTask.Name
			}
			// 从数据库中移除
			if err := dm.db.Delete(&dbTask).Error; err != nil {
				fmt.Printf("[Downloader] Failed to delete task from DB: %v\n", err)
			}
		} else if !exists {
			// 既不在内存，也不在 DB
			return fmt.Errorf("任务未找到")
		}
	} else if !exists {
		return fmt.Errorf("任务未找到")
	}

	fmt.Printf("[Downloader] Deleted task: %s. SavePath: %s, Name: %s, DeleteFiles: %v\n", infoHash, savePath, name, deleteFiles)

	// 删除物理文件
	if deleteFiles {
		// 注意：如果 Name == InfoHash，通常意味着还没获取到 Metadata，此时可能没有文件，或者文件名不确定，跳过删除以防误删
		if savePath != "" && name != "" && name != infoHash {
			// 尝试原始名称
			fullPath := filepath.Join(savePath, name)

			// 如果文件不存在，尝试 sanitize 后的名称（处理 Windows 非法字符）
			if _, err := os.Stat(fullPath); os.IsNotExist(err) {
				sanitizedName := sanitizePath(name)
				if sanitizedName != name {
					fmt.Printf("[Downloader] Original file not found, trying sanitized name: %s -> %s\n", name, sanitizedName)
					fullPath = filepath.Join(savePath, sanitizedName)
				}
			}

			// 检查是否存在
			if _, err := os.Stat(fullPath); err == nil {
				fmt.Printf("[Downloader] Deleting file/dir: %s\n", fullPath)
				if err := os.RemoveAll(fullPath); err != nil {
					fmt.Printf("[Downloader] Failed to delete file %s: %v\n", fullPath, err)
				} else {
					// 删除成功后，检查父目录是否为空
					// 只有当 savePath 不是根下载目录时才尝试删除
					if savePath != "" && filepath.Clean(savePath) != filepath.Clean(dm.dataDir) {
						entries, err := os.ReadDir(savePath)
						if err == nil && len(entries) == 0 {
							fmt.Printf("[Downloader] Deleting empty directory: %s\n", savePath)
							if err := os.Remove(savePath); err != nil {
								fmt.Printf("[Downloader] Failed to delete empty directory %s: %v\n", savePath, err)
							}
						}
					}
				}
			} else {
				fmt.Printf("[Downloader] File not found for deletion: %s (Original: %s)\n", fullPath, name)
			}
		} else {
			fmt.Printf("[Downloader] Skipped file deletion. SavePath: %s, Name: %s, InfoHash: %s\n", savePath, name, infoHash)
		}
	}

	return nil
}

// DeleteTasksByRSS 根据 RSS 链接前缀删除任务
func (dm *DownloadManager) DeleteTasksByRSS(rssPrefix string) error {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	if dm.db == nil {
		return fmt.Errorf("数据库未初始化")
	}

	var tasks []models.DownloadTask
	if err := dm.db.Where("rss_link LIKE ?", "%"+rssPrefix+"%").Find(&tasks).Error; err != nil {
		return fmt.Errorf("查询任务失败: %w", err)
	}

	fmt.Printf("[Downloader] Found %d tasks matching RSS prefix: %s\n", len(tasks), rssPrefix)

	for _, task := range tasks {
		// 1. Remove from memory
		if tTask, exists := dm.tasks[task.InfoHash]; exists {
			if tTask.t != nil {
				tTask.t.Drop()
			}
			delete(dm.tasks, task.InfoHash)
		}

		// 2. Delete from DB
		if err := dm.db.Delete(&task).Error; err != nil {
			fmt.Printf("[Downloader] Failed to delete task %s from DB: %v\n", task.InfoHash, err)
		}

		// 3. Delete files
		if task.SavePath != "" && task.Name != "" && task.Name != task.InfoHash {
			fullPath := filepath.Join(task.SavePath, task.Name)

			// Try sanitized name if original not found
			if _, err := os.Stat(fullPath); os.IsNotExist(err) {
				sanitizedName := sanitizePath(task.Name)
				if sanitizedName != task.Name {
					fullPath = filepath.Join(task.SavePath, sanitizedName)
				}
			}

			if _, err := os.Stat(fullPath); err == nil {
				fmt.Printf("[Downloader] Deleting file/dir: %s\n", fullPath)
				if err := os.RemoveAll(fullPath); err != nil {
					fmt.Printf("[Downloader] Failed to delete file %s: %v\n", fullPath, err)
				} else {
					// 检查父目录是否为空
					if task.SavePath != "" && filepath.Clean(task.SavePath) != filepath.Clean(dm.dataDir) {
						entries, err := os.ReadDir(task.SavePath)
						if err == nil && len(entries) == 0 {
							fmt.Printf("[Downloader] Deleting empty directory: %s\n", task.SavePath)
							if err := os.Remove(task.SavePath); err != nil {
								fmt.Printf("[Downloader] Failed to delete empty directory %s: %v\n", task.SavePath, err)
							}
						}
					}
				}
			}
		}
	}

	return nil
}

// Pause 暂停下载
func (dm *DownloadManager) Pause(infoHash string) error {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	task, exists := dm.tasks[infoHash]
	if !exists {
		return fmt.Errorf("任务未找到")
	}

	if !task.isPaused {
		task.t.SetMaxEstablishedConns(0)
		task.isPaused = true
		task.pausedByLimit = false
		// Update DB
		if dm.db != nil {
			dm.db.Model(&models.DownloadTask{}).Where("info_hash = ?", infoHash).Update("status", "paused")
		}
	}
	dm.enforceMaxConcurrentLocked()
	return nil
}

// Resume 继续下载
func (dm *DownloadManager) Resume(infoHash string) error {
	dm.mu.Lock()
	defer dm.mu.Unlock()

	task, exists := dm.tasks[infoHash]
	if !exists {
		return fmt.Errorf("任务未找到")
	}

	if task.isPaused {
		task.t.SetMaxEstablishedConns(defaultMaxEstablishedConns)
		if task.t.Info() != nil {
			task.t.DownloadAll()
		}
		task.isPaused = false
		// Update DB
		if dm.db != nil {
			dm.db.Model(&models.DownloadTask{}).Where("info_hash = ?", infoHash).Update("status", "downloading")
		}
	} else if task.pausedByLimit {
		task.t.SetMaxEstablishedConns(defaultMaxEstablishedConns)
		if task.t.Info() != nil {
			task.t.DownloadAll()
		}
		task.pausedByLimit = false
	}
	dm.enforceMaxConcurrentLocked()
	return nil
}

// SetMaxConcurrentTasks 设置同时下载的最大任务数，0 表示不限制
func (dm *DownloadManager) SetMaxConcurrentTasks(maxTasks int) {
	dm.mu.Lock()
	defer dm.mu.Unlock()
	dm.maxConcurrentTasks = maxTasks
	dm.enforceMaxConcurrentLocked()
}

// SetGlobalSpeedLimit 设置全局下载速度限制 (bytes/s)
func (dm *DownloadManager) SetGlobalSpeedLimit(bytesPerSec int64) {
	if dm.limiter == nil {
		return
	}
	if bytesPerSec <= 0 {
		dm.limiter.SetLimit(rate.Inf)
	} else {
		dm.limiter.SetLimit(rate.Limit(bytesPerSec))
	}
}

// Close 关闭客户端
func (dm *DownloadManager) Close() {
	close(dm.close)
	if dm.client != nil {
		dm.client.Close()
	}
}

// Init initializes the DownloadManager with a database connection and resumes tasks.
func (dm *DownloadManager) Init(db *gorm.DB) {
	dm.db = db
	var tasks []models.DownloadTask
	if err := dm.db.Find(&tasks).Error; err != nil {
		fmt.Printf("[Downloader] Failed to load tasks from DB: %v\n", err)
		return
	}

	fmt.Printf("[Downloader] Loaded %d tasks from DB\n", len(tasks))
	for _, task := range tasks {
		if task.Status == "completed" {
			// 如果是已完成任务，可能不需要恢复下载，但可能需要做种（这里暂时只考虑下载）
			// 如果要恢复显示，需要添加到 tasks map
			// 但这里我们只恢复未完成的
			continue
		}
		if task.MagnetLink != "" {
			go dm.resumeTaskFromDB(&task)
		}
	}
}

func (dm *DownloadManager) resumeTaskFromDB(task *models.DownloadTask) {
	fmt.Printf("[Downloader] Resuming task: %s\n", task.Name)

	// Re-add the magnet link
	var (
		spec *torrent.TorrentSpec
		err  error
	)
	if strings.HasPrefix(task.MagnetLink, "magnet:") {
		spec, err = torrent.TorrentSpecFromMagnetUri(task.MagnetLink)
	} else {
		// If the link is not a magnet link (e.g. HTTP URL), construct one from InfoHash
		// This allows resuming tasks added via .torrent URLs
		magnetLink := fmt.Sprintf("magnet:?xt=urn:btih:%s", task.InfoHash)
		spec, err = torrent.TorrentSpecFromMagnetUri(magnetLink)
	}
	if err != nil {
		fmt.Printf("[Downloader] Failed to resume task %s: %v\n", task.Name, err)
		task.Status = "error"
		dm.db.Save(task)
		return
	}
	saveDir := task.SavePath
	if saveDir == "" {
		saveDir = dm.getDownloadDir()
	}
	spec.Storage = dm.newTorrentStorage(saveDir)
	t, _, err := dm.client.AddTorrentSpec(spec)
	if err != nil {
		fmt.Printf("[Downloader] Failed to resume task %s: %v\n", task.Name, err)
		task.Status = "error"
		dm.db.Save(task)
		return
	}

	infoHash := t.InfoHash().HexString()

	// Add trackers
	go func() {
		trackers := getBestTrackers()
		if len(trackers) > 0 {
			var trackerList [][]string
			for _, tr := range trackers {
				if tr != "" {
					trackerList = append(trackerList, []string{tr})
				}
			}
			t.AddTrackers(trackerList)
		}
	}()

	dm.mu.Lock()
	dm.tasks[infoHash] = &downloadTask{
		t:         t,
		lastBytes: task.Downloaded,
		metadata:  *task,
	}
	if task.Status == "paused" {
		dm.tasks[infoHash].isPaused = true
		dm.tasks[infoHash].pausedByLimit = false
	}
	dm.enforceMaxConcurrentLocked()
	dm.mu.Unlock()

	if task.Status == "paused" {
		t.SetMaxEstablishedConns(0)
	} else {
		go func() {
			<-t.GotInfo()
			t.DownloadAll()
		}()
	}
}

func (dm *DownloadManager) enforceMaxConcurrentLocked() {
	if dm.maxConcurrentTasks <= 0 {
		for _, task := range dm.tasks {
			if task == nil || task.t == nil || task.isPaused || !task.pausedByLimit {
				continue
			}
			task.t.SetMaxEstablishedConns(defaultMaxEstablishedConns)
			if task.t.Info() != nil {
				task.t.DownloadAll()
			}
			task.pausedByLimit = false
		}
		return
	}

	activeCount := 0
	for _, task := range dm.tasks {
		if task == nil || task.t == nil || task.isPaused || task.pausedByLimit {
			continue
		}
		total := task.t.Length()
		if total > 0 && task.t.BytesCompleted() >= total {
			continue
		}
		activeCount++
	}

	if activeCount > dm.maxConcurrentTasks {
		needPause := activeCount - dm.maxConcurrentTasks
		for _, task := range dm.tasks {
			if needPause <= 0 {
				break
			}
			if task == nil || task.t == nil || task.isPaused || task.pausedByLimit {
				continue
			}
			total := task.t.Length()
			if total > 0 && task.t.BytesCompleted() >= total {
				continue
			}
			task.t.SetMaxEstablishedConns(0)
			task.pausedByLimit = true
			needPause--
		}
	}

	activeCount = 0
	for _, task := range dm.tasks {
		if task == nil || task.t == nil || task.isPaused || task.pausedByLimit {
			continue
		}
		total := task.t.Length()
		if total > 0 && task.t.BytesCompleted() >= total {
			continue
		}
		activeCount++
	}

	if activeCount >= dm.maxConcurrentTasks {
		return
	}

	needResume := dm.maxConcurrentTasks - activeCount
	for _, task := range dm.tasks {
		if needResume <= 0 {
			break
		}
		if task == nil || task.t == nil || task.isPaused || !task.pausedByLimit {
			continue
		}
		total := task.t.Length()
		if total > 0 && task.t.BytesCompleted() >= total {
			task.pausedByLimit = false
			continue
		}
		task.t.SetMaxEstablishedConns(defaultMaxEstablishedConns)
		if task.t.Info() != nil {
			task.t.DownloadAll()
		}
		task.pausedByLimit = false
		needResume--
	}
}
