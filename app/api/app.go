package api

import (
	"context"
	"fmt"
	"anime-rss-downloader/app/core"
	"anime-rss-downloader/app/models"
)

// AnimeListResponse defines the response structure for anime list
type AnimeListResponse struct {
	Total int64              `json:"total"`
	Items []models.AnimeInfo `json:"items"`
}

// App struct
type App struct {
	ctx             context.Context
	rssService      *core.RSSService
	downloadManager *core.DownloadManager
	bangumiService  *core.BangumiService
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{
		rssService:      core.NewRSSService(),
		downloadManager: core.NewDownloadManager(),
	}
}

// Startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx
	// Initialize DB here
	db, err := core.InitDB("anime.db")
	if err != nil {
		fmt.Printf("Error initializing DB: %v\n", err)
		return
	}
	a.bangumiService = core.NewBangumiService(db)
}

// AddSubscription fetches RSS and returns title
func (a *App) AddSubscription(url string) string {
	anime, episodes, err := a.rssService.Fetch(url)
	if err != nil {
		return "Error: " + err.Error()
	}
	return fmt.Sprintf("Added %s with %d episodes", anime.Title, len(episodes))
}

// DownloadEpisode starts a download
func (a *App) DownloadEpisode(link string) string {
	err := a.downloadManager.AddDownload(link)
	if err != nil {
		return "Error: " + err.Error()
	}
	return "Download started"
}

// AddBangumiSubscription 验证并添加 Bangumi RSS 订阅
func (a *App) AddBangumiSubscription(url string) string {
	if a.bangumiService == nil {
		return "错误: Bangumi 服务未初始化"
	}
	err := a.bangumiService.AddSubscription(url)
	if err != nil {
		return "错误: " + err.Error()
	}
	return "成功添加 Bangumi 订阅"
}

// GetAnimeList retrieves anime list with pagination
func (a *App) GetAnimeList(page, pageSize int) (*AnimeListResponse, error) {
	if a.bangumiService == nil {
		return nil, fmt.Errorf("服务未初始化")
	}

	infos, total, err := a.bangumiService.GetAnimeInfos(page, pageSize)
	if err != nil {
		return nil, err
	}

	return &AnimeListResponse{
		Total: total,
		Items: infos,
	}, nil
}
