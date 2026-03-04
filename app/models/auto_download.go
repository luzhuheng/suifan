package models

import "gorm.io/gorm"

type AutoDownloadTask struct {
	gorm.Model
	RSSLink  string `json:"rss_link" gorm:"uniqueIndex"`
	IsActive bool   `json:"is_active" gorm:"default:true"`
}
