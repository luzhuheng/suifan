package models

import "gorm.io/gorm"

// RSS represents an RSS subscription link
type RSS struct {
	gorm.Model
	Link string `json:"link" gorm:"uniqueIndex"`
}

// AnimeInfo represents metadata about an anime from Bangumi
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
}
