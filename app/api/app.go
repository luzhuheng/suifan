package api

import (
	"anime-rss-downloader/app/core"
	"anime-rss-downloader/app/models"
	"context"
	"fmt"
	"log"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// AnimeListResponse 定义番剧列表的响应结构
type AnimeListResponse struct {
	Total int64              `json:"total"`
	Items []models.AnimeInfo `json:"items"`
}

type LogContentResponse struct {
	Path    string `json:"path"`
	Content string `json:"content"`
}

// App 应用程序结构体
type App struct {
	ctx             context.Context
	rssService      *core.RSSService
	downloadManager *core.DownloadManager
	bangumiService  *core.BangumiService
	configService   *core.ConfigService
	autoDownloader  *core.AutoDownloader
	updateService   *core.UpdateService
	appDir          string
	logFilePath     string
}

// NewApp 创建一个新的 App 应用程序结构体
func NewApp() *App {
	appDir := resolveAppDir()
	cleanupStaleUpdates(appDir)
	logFilePath := filepath.Join(resolveRuntimeDir(), "Log")
	if err := setupLogFile(logFilePath); err != nil {
		fmt.Printf("Error initializing log file: %v\n", err)
	}
	configService := core.NewConfigService(filepath.Join(appDir, "config.json"))
	_ = configService.Load()
	config := configService.GetConfig()
	downloadPath := core.NormalizeDownloadPath(config.DownloadPath)

	return &App{
		rssService:      core.NewRSSService(),
		downloadManager: core.NewDownloadManager(downloadPath),
		configService:   configService,
		updateService:   core.NewUpdateService(appDir, AppVersion),
		appDir:          appDir,
		logFilePath:     logFilePath,
	}
}

// Startup 在应用程序启动时调用。保存上下文以便调用运行时方法
func (a *App) Startup(ctx context.Context) {
	a.ctx = ctx

	// 加载配置
	if err := a.configService.Load(); err != nil {
		fmt.Printf("Error loading config: %v\n", err)
	}

	// Apply speed limit from config
	config := a.configService.GetConfig()
	if config.DownloadSpeedLimit > 0 {
		a.downloadManager.SetGlobalSpeedLimit(config.DownloadSpeedLimit * 1024)
		fmt.Printf("Applied download speed limit: %d KB/s\n", config.DownloadSpeedLimit)
	}
	a.downloadManager.SetMaxConcurrentTasks(config.MaxConcurrentDownloads)

	if a.appDir == "" {
		a.appDir = resolveAppDir()
	}
	dbPath := filepath.Join(a.appDir, "anime.db")

	// 在此初始化数据库
	fmt.Printf("Database file location: %s\n", dbPath)
	db, err := core.InitDB(dbPath)
	if err != nil {
		fmt.Printf("Error initializing DB: %v\n", err)
		return
	}
	a.bangumiService = core.NewBangumiService(db)
	a.downloadManager.Init(db)
	a.autoDownloader = core.NewAutoDownloader(db, a.downloadManager)
	a.autoDownloader.Start()
}

func resolveAppDir() string {
	homeDir, err := os.UserHomeDir()
	if err == nil {
		appDir := filepath.Join(homeDir, ".suifan")
		if err := os.MkdirAll(appDir, 0755); err == nil {
			return appDir
		}
		fmt.Printf("Error creating app dir: %v. Fallback to suifan_data\n", err)
	} else {
		fmt.Printf("Error getting user home dir: %v. Fallback to suifan_data\n", err)
	}
	_ = os.MkdirAll("suifan_data", 0755)
	return "suifan_data"
}

func resolveRuntimeDir() string {
	execPath, err := os.Executable()
	if err == nil && execPath != "" {
		return filepath.Dir(execPath)
	}

	wd, err := os.Getwd()
	if err == nil && wd != "" {
		return wd
	}

	return "."
}

// cleanupStaleUpdates 清理历史更新残留文件，避免 updates 目录长期占用空间
func cleanupStaleUpdates(appDir string) {
	if strings.TrimSpace(appDir) == "" {
		return
	}
	updatesDir := filepath.Clean(filepath.Join(appDir, "updates"))
	execPath, err := os.Executable()
	if err == nil && execPath != "" {
		execDir := filepath.Clean(filepath.Dir(execPath))
		if strings.EqualFold(execDir, updatesDir) {
			return
		}
	}
	entries, err := os.ReadDir(updatesDir)
	if err != nil {
		return
	}
	for _, entry := range entries {
		_ = os.RemoveAll(filepath.Join(updatesDir, entry.Name()))
	}
	_ = os.Remove(updatesDir)
}

func setupLogFile(logFilePath string) error {
	if err := os.MkdirAll(filepath.Dir(logFilePath), 0755); err != nil {
		return err
	}

	file, err := os.OpenFile(logFilePath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0644)
	if err != nil {
		return err
	}

	os.Stdout = file
	os.Stderr = file
	log.SetOutput(file)
	log.SetFlags(log.LstdFlags | log.Lmicroseconds)
	return nil
}

// DownloadEpisode 开始下载
func (a *App) DownloadEpisode(link, rssLink, animeTitle, episodeTitle string) string {
	err := a.downloadManager.AddDownload(link, rssLink, animeTitle)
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

// DeleteBangumiSubscription 删除 Bangumi 订阅
// deleteFiles: 是否同时删除下载的文件
func (a *App) DeleteBangumiSubscription(bangumiId string, deleteFiles bool) string {
	if a.bangumiService == nil {
		return "错误: Bangumi 服务未初始化"
	}
	err := a.bangumiService.DeleteSubscription(bangumiId)
	if err != nil {
		return "错误: " + err.Error()
	}

	if deleteFiles && a.downloadManager != nil {
		// RSS Link format usually contains bangumiId
		// We use the same prefix logic as in BangumiService
		prefix := "bangumiId=" + bangumiId
		if err := a.downloadManager.DeleteTasksByRSS(prefix); err != nil {
			return fmt.Sprintf("订阅已取消，但删除文件失败: %v", err)
		}
	}

	return "成功删除 Bangumi 订阅"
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

// GetAnimeInfo 获取单个番剧信息
func (a *App) GetAnimeInfo(bangumiId string) (*models.AnimeInfo, error) {
	if a.bangumiService == nil {
		return nil, fmt.Errorf("服务未初始化")
	}
	return a.bangumiService.GetAnimeInfo(bangumiId)
}

// GetBangumiRSSContent 获取指定 bangumiId 的 RSS 内容（XML字符串）和 RSS 链接
// 优先使用第一个 RSS 链接
func (a *App) GetBangumiRSSContent(bangumiId string) (*models.RSSContent, error) {
	if a.bangumiService == nil {
		return nil, fmt.Errorf("服务未初始化")
	}
	links, err := a.bangumiService.GetRSSLinks(bangumiId)
	if err != nil {
		return nil, err
	}
	if len(links) == 0 {
		return nil, fmt.Errorf("未找到该番剧的 RSS 订阅链接")
	}

	// 默认使用第一个链接
	rssLink := links[0]
	content, err := a.FetchRSS(rssLink)
	if err != nil {
		return nil, err
	}

	// 尝试获取番剧信息以获取过滤条件
	var include, exclude string
	info, err := a.bangumiService.GetAnimeInfo(bangumiId)
	if err == nil && info != nil {
		include = info.IncludeKeywords
		exclude = info.ExcludeKeywords
	}

	// 检查是否已添加到自动下载
	isAutoDownload := false
	if a.autoDownloader != nil {
		isAutoDownload = a.autoDownloader.HasTask(rssLink)
	}

	return &models.RSSContent{
		RSSLink:         rssLink,
		Content:         content,
		IncludeKeywords: include,
		ExcludeKeywords: exclude,
		IsAutoDownload:  isAutoDownload,
	}, nil
}

// UpdateAnimeFilters 更新番剧过滤条件
func (a *App) UpdateAnimeFilters(bangumiId string, include string, exclude string) string {
	if a.bangumiService == nil {
		return "Error: 服务未初始化"
	}
	err := a.bangumiService.UpdateAnimeFilters(bangumiId, include, exclude)
	if err != nil {
		return "Error: " + err.Error()
	}
	return "Success"
}

// FetchRSS 直接获取 RSS 内容（字符串），用于前端解析
func (a *App) FetchRSS(uri string) (string, error) {
	url := "https://mikanime.tv/RSS" + uri
	resp, err := a.rssService.FetchRaw(url)
	if err != nil {
		return "", err
	}
	return resp, nil
}

// GetBangumiCoverFlowByDayOfWeek 获取米卡当季番剧展示 HTML
func (a *App) GetBangumiCoverFlowByDayOfWeek(year string, seasonStr string) (string, error) {
	query := url.Values{}
	query.Set("year", year)
	query.Set("seasonStr", seasonStr)
	headers := map[string]string{
		"Connection": "keep-alive",
	}
	targetURL := "https://mikanime.tv/Home/BangumiCoverFlowByDayOfWeek?" + query.Encode()
	return a.rssService.FetchRawWithHeaders(targetURL, headers)
}

func (a *App) GetMikanBangumiPage(bangumiId string) (string, error) {
	headers := map[string]string{
		"Connection": "keep-alive",
	}
	targetURL := fmt.Sprintf("https://mikanime.tv/Home/Bangumi/%s", url.PathEscape(bangumiId))
	return a.rssService.FetchRawWithHeaders(targetURL, headers)
}

// GetDownloadStatus 批量获取下载状态
func (a *App) GetDownloadStatus(magnetLinks []string) map[string]string {
	return a.downloadManager.GetTasksStatus(magnetLinks)
}

// GetDownloads 获取下载列表
func (a *App) GetDownloads() []core.DownloadInfo {
	return a.downloadManager.GetDownloads()
}

// PauseDownload 暂停下载
func (a *App) PauseDownload(infoHash string) string {
	err := a.downloadManager.Pause(infoHash)
	if err != nil {
		return "Error: " + err.Error()
	}
	return "Success"
}

// ResumeDownload 继续下载
func (a *App) ResumeDownload(infoHash string) string {
	err := a.downloadManager.Resume(infoHash)
	if err != nil {
		return "Error: " + err.Error()
	}
	return "Success"
}

// DeleteDownload 删除下载任务
func (a *App) DeleteDownload(infoHash string, deleteFiles bool) string {
	err := a.downloadManager.Delete(infoHash, deleteFiles)
	if err != nil {
		return "Error: " + err.Error()
	}
	return "Success"
}

// SetDownloadSpeedLimit 设置下载速度限制 (KB/s)
func (a *App) SetDownloadSpeedLimit(limitKB int64) string {
	// 转换为 bytes/s
	limit := limitKB * 1024
	a.downloadManager.SetGlobalSpeedLimit(limit)
	return fmt.Sprintf("Speed limit set to %d KB/s", limitKB)
}

// SetMaxConcurrentDownloads 设置同时下载的最大任务数
func (a *App) SetMaxConcurrentDownloads(maxTasks int) string {
	if maxTasks < 0 {
		return "Error: maxTasks 不能小于 0"
	}
	a.downloadManager.SetMaxConcurrentTasks(maxTasks)
	return fmt.Sprintf("Max concurrent downloads set to %d", maxTasks)
}

// AddAutoDownloadTask 添加自动下载任务
func (a *App) AddAutoDownloadTask(rssLink string) string {
	if a.autoDownloader == nil {
		return "Error: 服务未初始化"
	}
	err := a.autoDownloader.AddTask(rssLink)
	if err != nil {
		return "Error: " + err.Error()
	}
	return "Success"
}

// RemoveAutoDownloadTask 删除自动下载任务
func (a *App) RemoveAutoDownloadTask(rssLink string) string {
	if a.autoDownloader == nil {
		return "Error: 服务未初始化"
	}
	err := a.autoDownloader.RemoveTask(rssLink)
	if err != nil {

		return "Error: " + err.Error()
	}
	return "Success"
}

func (a *App) GetAutoDownloadTasks() ([]models.AutoDownloadTask, error) {
	if a.autoDownloader == nil {
		return nil, fmt.Errorf("服务未初始化")
	}
	return a.autoDownloader.ListTasks()
}

// GetConfig 返回当前配置
func (a *App) GetConfig() *models.Config {
	return a.configService.GetConfig()
}

// SaveConfig 更新配置
func (a *App) SaveConfig(config models.Config) string {
	config.DownloadPath = core.NormalizeDownloadPath(config.DownloadPath)
	err := a.configService.Save(&config)
	if err != nil {
		return "Error: " + err.Error()
	}
	a.downloadManager.SetDownloadDir(config.DownloadPath)
	a.downloadManager.SetGlobalSpeedLimit(config.DownloadSpeedLimit * 1024)
	a.downloadManager.SetMaxConcurrentTasks(config.MaxConcurrentDownloads)
	return "配置保存成功"
}

func (a *App) GetOpenBrowserOnStartup() bool {
	config := a.configService.GetConfig()
	return config.OpenBrowserOnStartup
}

func (a *App) SetOpenBrowserOnStartup(enabled bool) string {
	config := a.configService.GetConfig()
	config.OpenBrowserOnStartup = enabled
	if err := a.configService.Save(config); err != nil {
		return "Error: " + err.Error()
	}
	return "启动浏览器开关已更新"
}

func (a *App) CheckForUpdate() (*models.UpdateInfo, error) {
	config := a.configService.GetConfig()
	return a.updateService.Check(config)
}

func (a *App) StartUpdate() (string, error) {
	config := a.configService.GetConfig()
	version, err := a.updateService.StartUpdate(config)
	if err != nil {
		return "", err
	}
	go func() {
		time.Sleep(1500 * time.Millisecond)
		os.Exit(0)
	}()
	return "正在更新到版本 " + version + "，程序将自动重启", nil
}

func (a *App) SkipUpdateVersion(version string) string {
	config := a.configService.GetConfig()
	config.SkippedUpdateVersion = version
	if err := a.configService.Save(config); err != nil {
		return "Error: " + err.Error()
	}
	return "已跳过版本 " + version
}

// GetLogContent 获取运行日志内容
func (a *App) GetLogContent() (*LogContentResponse, error) {
	if a.logFilePath == "" {
		return &LogContentResponse{
			Path:    "",
			Content: "",
		}, nil
	}

	data, err := os.ReadFile(a.logFilePath)
	if err != nil {
		return nil, err
	}

	const maxBytes = 512 * 1024
	if len(data) > maxBytes {
		data = data[len(data)-maxBytes:]
	}

	return &LogContentResponse{
		Path:    a.logFilePath,
		Content: string(data),
	}, nil
}

// ClearLogContent 清空运行日志内容
func (a *App) ClearLogContent() (string, error) {
	if a.logFilePath == "" {
		return "", fmt.Errorf("日志文件路径未初始化")
	}

	file, err := os.OpenFile(a.logFilePath, os.O_CREATE|os.O_TRUNC|os.O_WRONLY, 0644)
	if err != nil {
		return "", err
	}
	if err := file.Close(); err != nil {
		return "", err
	}

	return "日志已清空", nil
}
