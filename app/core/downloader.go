package core

import (
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/anacrolix/torrent"
	"golang.org/x/time/rate"
)

// DownloadInfo 用于前端展示
type DownloadInfo struct {
	InfoHash   string  `json:"infoHash"`
	Name       string  `json:"name"`
	Progress   float64 `json:"progress"`   // 0-100
	Speed      int64   `json:"speed"`      // bytes/s
	TotalSize  int64   `json:"totalSize"`  // bytes
	Downloaded int64   `json:"downloaded"` // bytes
	State      string  `json:"state"`      // metadata, downloading, paused, completed, seeding
	Peers      int     `json:"peers"`
}

type downloadTask struct {
	t         *torrent.Torrent
	lastBytes int64
	speed     int64
	isPaused  bool
}

type DownloadManager struct {
	client  *torrent.Client
	limiter *rate.Limiter
	tasks   map[string]*downloadTask
	mu      sync.RWMutex
	close   chan struct{}
}

func NewDownloadManager(dataDir string) *DownloadManager {
	cfg := torrent.NewDefaultClientConfig()
	if dataDir == "" {
		dataDir = "downloads"
	}
	cfg.DataDir = dataDir // 下载目录
	cfg.NoUpload = true   // 默认不上传
	cfg.ListenPort = 0    // 使用随机端口，避免冲突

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
	}

	// 启动监控协程
	go dm.monitor()

	fmt.Printf("[Downloader] DownloadManager initialized. DataDir: %s\n", cfg.DataDir)

	return dm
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
			dm.mu.Unlock()
		}
	}
}

func (dm *DownloadManager) AddDownload(magnetLink string) error {
	// 如果不是 magnet 链接，尝试从 .torrent 文件路径添加
	// 这里简化处理，假设传入的是 magnet 链接或 .torrent URL
	// 如果是 .torrent URL，实际上 anacrolix/torrent 库的 AddMagnet 不支持 HTTP URL
	// 需要先下载 .torrent 文件，或者直接使用 AddTorrentFromFile
	// 但考虑到目前接口定义，我们假设 magnetLink 可能是 magnet:?xt... 或者是 .torrent 的 HTTP URL

	var t *torrent.Torrent
	var err error

	// 简单的判断
	if len(magnetLink) > 4 && magnetLink[:4] == "http" {
		fmt.Printf("[Downloader] Adding torrent from URL: %s\n", magnetLink)

		// 下载 torrent 文件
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

		// 创建临时文件
		tmpFile, err := os.CreateTemp("", "suifan-*.torrent")
		if err != nil {
			fmt.Printf("[Downloader] Failed to create temp file: %v\n", err)
			return err
		}
		defer os.Remove(tmpFile.Name()) // Clean up

		// 将内容写入临时文件
		_, err = io.Copy(tmpFile, resp.Body)
		if err != nil {
			tmpFile.Close()
			fmt.Printf("[Downloader] Failed to write torrent to temp file: %v\n", err)
			return err
		}
		tmpFile.Close()

		// 从文件添加下载
		t, err = dm.client.AddTorrentFromFile(tmpFile.Name())
	} else {
		fmt.Printf("[Downloader] Adding magnet link: %s\n", magnetLink)
		t, err = dm.client.AddMagnet(magnetLink)
	}

	if err != nil {
		fmt.Printf("[Downloader] Failed to add magnet: %v\n", err)
		return err
	}

	infoHash := t.InfoHash().HexString()
	fmt.Printf("[Downloader] Added torrent with InfoHash: %s\n", infoHash)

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
			t: t,
		}
		fmt.Printf("[Downloader] Task created for InfoHash: %s\n", infoHash)
	} else {
		fmt.Printf("[Downloader] Task already exists for InfoHash: %s\n", infoHash)
	}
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

// GetDownloads 获取所有下载任务的列表
func (dm *DownloadManager) GetDownloads() []DownloadInfo {
	dm.mu.RLock()
	defer dm.mu.RUnlock()

	var list []DownloadInfo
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
		} else if task.isPaused {
			state = "paused"
		} else if completed == total && total > 0 {
			state = "completed"
		}

		name := t.Name()
		if name == "" {
			name = infoHash
		}

		list = append(list, DownloadInfo{
			InfoHash:   infoHash,
			Name:       name,
			Progress:   progress,
			Speed:      task.speed,
			TotalSize:  total,
			Downloaded: completed,
			State:      state,
			Peers:      stats.ActivePeers,
		})
	}
	return list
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
	}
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
		task.t.SetMaxEstablishedConns(80) // 恢复默认值
		if task.t.Info() != nil {
			task.t.DownloadAll()
		}
		task.isPaused = false
	}
	return nil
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
