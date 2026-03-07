package models

// Config 表示用户配置
type Config struct {
	DownloadPath           string `json:"download_path"`
	DownloadSpeedLimit     int64  `json:"download_speed_limit"` // KB/s, 0 means unlimited
	MaxConcurrentDownloads int    `json:"max_concurrent_downloads"`
	OpenBrowserOnStartup   bool   `json:"open_browser_on_startup"`
}
