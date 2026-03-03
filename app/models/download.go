package models

import "gorm.io/gorm"

type DownloadTask struct {
	gorm.Model
	InfoHash   string  `json:"info_hash" gorm:"uniqueIndex"`
	Name       string  `json:"name"`
	Status     string  `json:"status"` // downloading, paused, completed, error, metadata
	Progress   float64 `json:"progress"`
	SavePath   string  `json:"save_path"`
	RSSLink    string  `json:"rss_link"`
	TotalSize  int64   `json:"total_size"`
	Downloaded int64   `json:"downloaded"`
	UploadSize int64   `json:"upload_size"` // Uploaded bytes
	Speed      int64   `json:"speed"`       // Current speed in bytes/s
	MagnetLink string  `json:"magnet_link"`
}
