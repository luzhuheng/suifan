package models

import (
	"time"

	"gorm.io/gorm"
)

// Anime 表示一个番剧系列的订阅
type Anime struct {
	gorm.Model
	Title       string `json:"title"`
	RssURL      string `json:"rss_url"`
	FilterRegex string `json:"filter_regex"` // 用于过滤剧集的可选正则表达式
	Episodes    []Episode `json:"episodes" gorm:"foreignKey:AnimeID"`
}

// Episode 表示番剧的单集
type Episode struct {
	gorm.Model
	AnimeID     uint      `json:"anime_id"`
	Title       string    `json:"title"`
	Link        string    `json:"link"`        // 磁力链接或种子 URL
	PubDate     time.Time `json:"pub_date"`
	IsDownloaded bool     `json:"is_downloaded"`
	FilePath    string    `json:"file_path"`   // 下载后的本地路径
}
