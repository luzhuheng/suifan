package api

import (
	"anime-rss-downloader/app/core"
	"anime-rss-downloader/app/models"
	"context"
	"fmt"
)

// AnimeListResponse 定义番剧列表的响应结构
type AnimeListResponse struct {
	Total int64              `json:"total"`
	Items []models.AnimeInfo `json:"items"`
}

// App 应用程序结构体
type App struct {
	ctx             context.Context
	rssService      *core.RSSService
	downloadManager *core.DownloadManager
	bangumiService  *core.BangumiService
	configService   *core.ConfigService
}

// NewApp 创建一个新的 App 应用程序结构体
func NewApp() *App {
	return &App{
		rssService:      core.NewRSSService(),
		downloadManager: core.NewDownloadManager(),
		configService:   core.NewConfigService("config.json"),
	}
}

// Startup 在应用程序启动时调用。保存上下文以便调用运行时方法
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx

	// 加载配置
	if err := a.configService.Load(); err != nil {
		fmt.Printf("Error loading config: %v\n", err)
	}

	// 在此初始化数据库
	db, err := core.InitDB("anime.db")
	if err != nil {
		fmt.Printf("Error initializing DB: %v\n", err)
		return
	}
	a.bangumiService = core.NewBangumiService(db)
}

// AddSubscription 获取 RSS 并返回标题
func (a *App) AddSubscription(url string) string {
	anime, episodes, err := a.rssService.Fetch(url)
	if err != nil {
		return "Error: " + err.Error()
	}
	return fmt.Sprintf("Added %s with %d episodes", anime.Title, len(episodes))
}

// DownloadEpisode 开始下载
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

// GetAnimeList 获取带分页的番剧列表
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

// GetConfig 返回当前配置
func (a *App) GetConfig() *models.Config {
	return a.configService.GetConfig()
}

// SaveConfig 更新配置
func (a *App) SaveConfig(config models.Config) string {
	err := a.configService.Save(&config)
	if err != nil {
		return "Error: " + err.Error()
	}
	return "配置保存成功"
}
