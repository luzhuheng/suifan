package core

import (
	"anime-rss-downloader/app/models"

	"github.com/glebarez/sqlite"
	"gorm.io/gorm"
)

func InitDB(path string) (*gorm.DB, error) {
	db, err := gorm.Open(sqlite.Open(path), &gorm.Config{})
	if err != nil {
		return nil, err
	}

	// 自动迁移
	err = db.AutoMigrate(
		&models.Anime{},
		&models.Episode{},
		&models.AnimeInfo{},
		&models.RSS{},
		&models.DownloadTask{},
		&models.AutoDownloadTask{},
	)
	return db, err
}
