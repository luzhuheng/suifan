package models

import "gorm.io/gorm"

// RSS 表示一个 RSS 订阅链接
type RSS struct {
	gorm.Model
	Link string `json:"link" gorm:"uniqueIndex"`
}

// AnimeInfo 表示来自 Bangumi 的番剧元数据
type AnimeInfo struct {
	gorm.Model
	BangumiID       string `json:"bangumi_id" gorm:"uniqueIndex"`
	Title           string `json:"title"`
	BroadcastDate   string `json:"broadcast_date"`   // 放送日期
	TotalEpisodes   string `json:"total_episodes"`   // 总集数
	BroadcastStart  string `json:"broadcast_start"`  // 放送开始
	OfficialWebsite string `json:"official_website"` // 官方网站
	ProjectLink     string `json:"project_link"`     // Bangumi番组计划链接
	PosterURL       string `json:"poster_url"`       // 海报链接
	IncludeKeywords string `json:"include_keywords"` // 必须包含的关键词
	ExcludeKeywords string `json:"exclude_keywords"` // 必须排除的关键词
	IsAutoDownload  bool   `json:"is_auto_download"` // 是否开启自动下载
	IsDelete        bool   `json:"is_delete"`        // 是否已删除
}

// RSSContent 包含 RSS 链接和内容
type RSSContent struct {
	RSSLink         string `json:"rssLink"`
	Content         string `json:"content"`
	IncludeKeywords string `json:"include_keywords"` // 必须包含的关键词
	ExcludeKeywords string `json:"exclude_keywords"` // 必须排除的关键词
	IsAutoDownload  bool   `json:"is_auto_download"` // 是否开启自动下载
}
