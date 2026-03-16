package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"anime-rss-downloader/app/api"
)

// Handler 处理 HTTP 请求
type Handler struct {
	app *api.App
}

// NewHandler 创建一个新的 HTTP 处理器
func NewHandler(app *api.App) *Handler {
	return &Handler{app: app}
}

// AddBangumiSubscription 处理添加 Bangumi 订阅请求
// POST /api/subscriptions/bangumi
func (h *Handler) AddBangumiSubscription(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		Url string `json:"url"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if payload.Url == "" {
		http.Error(w, "URL is required", http.StatusBadRequest)
		return
	}

	result := h.app.AddBangumiSubscription(payload.Url)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))
}

// DeleteBangumiSubscription 处理删除 Bangumi 订阅请求
// DELETE /api/subscriptions/bangumi
func (h *Handler) DeleteBangumiSubscription(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		BangumiId   string `json:"bangumiId"`
		DeleteFiles bool   `json:"deleteFiles"`
	}

	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}

	if payload.BangumiId == "" {
		http.Error(w, "bangumiId is required", http.StatusBadRequest)
		return
	}

	result := h.app.DeleteBangumiSubscription(payload.BangumiId, payload.DeleteFiles)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))
}

// GetAnimeList 处理获取动画列表请求
// GET /api/bangumi/list
func (h *Handler) GetAnimeList(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	query := r.URL.Query()
	page, _ := strconv.Atoi(query.Get("page"))
	if page < 1 {
		page = 1
	}

	pageSize, _ := strconv.Atoi(query.Get("pageSize"))
	if pageSize < 1 {
		pageSize = 10
	}

	resp, err := h.app.GetAnimeList(page, pageSize)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get anime list: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(resp); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

// GetAnimeInfo 获取单个番剧信息
// GET /api/bangumi/info?bangumiId=123
func (h *Handler) GetAnimeInfo(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	bangumiId := r.URL.Query().Get("bangumiId")
	if bangumiId == "" {
		http.Error(w, "bangumiId is required", http.StatusBadRequest)
		return
	}

	info, err := h.app.GetAnimeInfo(bangumiId)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get anime info: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(info); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}
}

// GetBangumiRSSContent 获取 Bangumi RSS 内容
// GET /api/bangumi/rss/content?bangumiId=123
func (h *Handler) GetBangumiRSSContent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	bangumiId := r.URL.Query().Get("bangumiId")
	if bangumiId == "" {
		http.Error(w, "bangumiId is required", http.StatusBadRequest)
		return
	}

	result, err := h.app.GetBangumiRSSContent(bangumiId)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get rss content: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	// 允许跨域
	w.Header().Set("Access-Control-Allow-Origin", "*")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// GetBangumiCoverFlowByDayOfWeek 代理米卡当季番剧 HTML，避免前端跨域
// GET /api/mikan/bangumi/coverflow?year=2026&seasonStr=春
func (h *Handler) GetBangumiCoverFlowByDayOfWeek(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	year := r.URL.Query().Get("year")
	seasonStr := r.URL.Query().Get("seasonStr")
	if year == "" || seasonStr == "" {
		http.Error(w, "year and seasonStr are required", http.StatusBadRequest)
		return
	}

	result, err := h.app.GetBangumiCoverFlowByDayOfWeek(year, seasonStr)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get cover flow content: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(result))
}

func (h *Handler) GetMikanBangumiPage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	bangumiId := r.URL.Query().Get("bangumiId")
	if bangumiId == "" {
		http.Error(w, "bangumiId is required", http.StatusBadRequest)
		return
	}

	result, err := h.app.GetMikanBangumiPage(bangumiId)
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get bangumi page: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(result))
}

// UpdateAnimeFilters 更新番剧过滤条件
// POST /api/bangumi/filters
func (h *Handler) UpdateAnimeFilters(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		BangumiId       string `json:"bangumiId"`
		IncludeKeywords string `json:"includeKeywords"`
		ExcludeKeywords string `json:"excludeKeywords"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if payload.BangumiId == "" {
		http.Error(w, "bangumiId is required", http.StatusBadRequest)
		return
	}

	result := h.app.UpdateAnimeFilters(payload.BangumiId, payload.IncludeKeywords, payload.ExcludeKeywords)
	if result != "Success" {
		http.Error(w, result, http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))
}

// HandleConfig 处理配置的获取和保存
// GET/POST /api/config
func (h *Handler) HandleConfig(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		config := h.app.GetConfig()
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(config); err != nil {
			http.Error(w, "Failed to encode config", http.StatusInternalServerError)
		}
		return
	}

	if r.Method == http.MethodPost {
		config := h.app.GetConfig()
		if err := json.NewDecoder(r.Body).Decode(config); err != nil {
			http.Error(w, "Invalid JSON body", http.StatusBadRequest)
			return
		}

		result := h.app.SaveConfig(*config)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte(result))
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func (h *Handler) HandleOpenBrowserOnStartup(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		_ = json.NewEncoder(w).Encode(map[string]bool{
			"openBrowserOnStartup": h.app.GetOpenBrowserOnStartup(),
		})
		return
	}

	if r.Method == http.MethodPost {
		var payload struct {
			OpenBrowserOnStartup *bool `json:"openBrowserOnStartup"`
		}
		if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
			http.Error(w, "Invalid JSON body", http.StatusBadRequest)
			return
		}
		if payload.OpenBrowserOnStartup == nil {
			http.Error(w, "openBrowserOnStartup is required", http.StatusBadRequest)
			return
		}

		result := h.app.SetOpenBrowserOnStartup(*payload.OpenBrowserOnStartup)
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Write([]byte(result))
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func (h *Handler) HandleUpdateCheck(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	result, err := h.app.CheckForUpdate()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to check update: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

func (h *Handler) HandleUpdateStart(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	result, err := h.app.StartUpdate()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to start update: %v", err), http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))
}

func (h *Handler) HandleSkipUpdateVersion(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		Version string `json:"version"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON body", http.StatusBadRequest)
		return
	}
	if payload.Version == "" {
		http.Error(w, "version is required", http.StatusBadRequest)
		return
	}

	result := h.app.SkipUpdateVersion(payload.Version)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))
}

// GetLogContent 获取日志内容
func (h *Handler) GetLogContent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	result, err := h.app.GetLogContent()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get log content: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}

// ClearLogContent 清空日志内容
func (h *Handler) ClearLogContent(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	result, err := h.app.ClearLogContent()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to clear log content: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(result))
}

// DownloadEpisode 处理下载请求
// POST /api/download
func (h *Handler) DownloadEpisode(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		Link         string `json:"link"`
		RSSLink      string `json:"rssLink"`
		AnimeTitle   string `json:"animeTitle"`
		EpisodeTitle string `json:"episodeTitle"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	result := h.app.DownloadEpisode(payload.Link, payload.RSSLink, payload.AnimeTitle, payload.EpisodeTitle)
	w.Write([]byte(result))
}

// GetDownloads 获取下载列表
// GET /api/downloads
func (h *Handler) GetDownloads(w http.ResponseWriter, r *http.Request) {
	list := h.app.GetDownloads()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(list)
}

// GetDownloadStatus 获取下载状态
// POST /api/download/status
func (h *Handler) GetDownloadStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		MagnetLinks []string `json:"magnetLinks"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	statusMap := h.app.GetDownloadStatus(payload.MagnetLinks)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(statusMap)
}

// ControlDownload 控制下载（暂停/继续）
// POST /api/download/control
func (h *Handler) ControlDownload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		InfoHash    string `json:"infoHash"`
		Action      string `json:"action"` // "pause" or "resume" or "delete"
		DeleteFiles bool   `json:"deleteFiles"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	var result string
	if payload.Action == "pause" {
		result = h.app.PauseDownload(payload.InfoHash)
	} else if payload.Action == "resume" {
		result = h.app.ResumeDownload(payload.InfoHash)
	} else if payload.Action == "delete" {
		result = h.app.DeleteDownload(payload.InfoHash, payload.DeleteFiles)
	} else {
		http.Error(w, "Invalid action", http.StatusBadRequest)
		return
	}

	w.Write([]byte(result))
}

// SetSpeedLimit 设置限速
// POST /api/download/limit
func (h *Handler) SetSpeedLimit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		LimitKB int64 `json:"limitKB"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	result := h.app.SetDownloadSpeedLimit(payload.LimitKB)
	w.Write([]byte(result))
}

// SetMaxConcurrentDownloads 设置同时下载的最大任务数
// POST /api/download/max-concurrent
func (h *Handler) SetMaxConcurrentDownloads(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		MaxTasks int `json:"maxTasks"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if payload.MaxTasks < 0 {
		http.Error(w, "maxTasks must be >= 0", http.StatusBadRequest)
		return
	}

	result := h.app.SetMaxConcurrentDownloads(payload.MaxTasks)
	w.Write([]byte(result))
}

// AddAutoDownloadTask 添加自动下载任务
// POST /api/download/auto
func (h *Handler) AddAutoDownloadTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		RSSLink string `json:"rssLink"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if payload.RSSLink == "" {
		http.Error(w, "rssLink is required", http.StatusBadRequest)
		return
	}

	result := h.app.AddAutoDownloadTask(payload.RSSLink)
	w.Write([]byte(result))
}

// RemoveAutoDownloadTask 删除自动下载任务
// DELETE /api/download/auto
func (h *Handler) RemoveAutoDownloadTask(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodDelete {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var payload struct {
		RSSLink string `json:"rssLink"`
	}
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if payload.RSSLink == "" {
		http.Error(w, "rssLink is required", http.StatusBadRequest)
		return
	}

	result := h.app.RemoveAutoDownloadTask(payload.RSSLink)
	w.Write([]byte(result))
}

func (h *Handler) GetAutoDownloadTasks(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	result, err := h.app.GetAutoDownloadTasks()
	if err != nil {
		http.Error(w, fmt.Sprintf("Failed to get auto download tasks: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(result); err != nil {
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
	}
}
