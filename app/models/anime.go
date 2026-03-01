package models

import (
	"time"

	"gorm.io/gorm"
)

// Anime represents a subscription to an anime series
type Anime struct {
	gorm.Model
	Title       string `json:"title"`
	RssURL      string `json:"rss_url"`
	FilterRegex string `json:"filter_regex"` // Optional regex to filter episodes
	Episodes    []Episode `json:"episodes" gorm:"foreignKey:AnimeID"`
}

// Episode represents a single episode of an anime
type Episode struct {
	gorm.Model
	AnimeID     uint      `json:"anime_id"`
	Title       string    `json:"title"`
	Link        string    `json:"link"`        // Magnet link or torrent URL
	PubDate     time.Time `json:"pub_date"`
	IsDownloaded bool     `json:"is_downloaded"`
	FilePath    string    `json:"file_path"`   // Local path if downloaded
}
