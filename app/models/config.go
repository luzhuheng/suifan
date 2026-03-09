package models

// Config 表示用户配置
type Config struct {
	DownloadPath           string `json:"download_path"`
	DownloadSpeedLimit     int64  `json:"download_speed_limit"` // KB/s, 0 means unlimited
	MaxConcurrentDownloads int    `json:"max_concurrent_downloads"`
	OpenBrowserOnStartup   bool   `json:"open_browser_on_startup"`
	AutoCheckUpdate        bool   `json:"auto_check_update"`
	GithubLatestReleaseAPI string `json:"github_latest_release_api"`
	GiteeLatestReleaseAPI  string `json:"gitee_latest_release_api"`
	SkippedUpdateVersion   string `json:"skipped_update_version"`
}
