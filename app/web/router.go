package web

import (
	"anime-rss-downloader/app/api"
	"net/http"
)

// NewServer 创建一个新的配置了路由的 HTTP 服务复用器
func NewServer(app *api.App) http.Handler {
	handler := NewHandler(app)
	mux := http.NewServeMux()

	// 1. 添加/删除 Bangumi 订阅
	// Web: POST /api/subscriptions/bangumi (body: { url: string })
	// Web: DELETE /api/subscriptions/bangumi (body: { bangumiId: string })
	mux.HandleFunc("/api/subscriptions/bangumi", enableCors(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			handler.AddBangumiSubscription(w, r)
		} else if r.Method == http.MethodDelete {
			handler.DeleteBangumiSubscription(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	// 2. 获取动画列表
	// Web: GET /api/bangumi/list?page=1&pageSize=10
	mux.HandleFunc("/api/bangumi/list", enableCors(handler.GetAnimeList))

	// 2.1 获取单个动画信息
	// Web: GET /api/bangumi/info?bangumiId=123
	mux.HandleFunc("/api/bangumi/info", enableCors(handler.GetAnimeInfo))

	// 4. 获取指定 Bangumi 的 RSS 内容
	// Web: GET /api/bangumi/rss/content?bangumiId=123
	mux.HandleFunc("/api/bangumi/rss/content", enableCors(handler.GetBangumiRSSContent))

	// 4.1 获取米卡当季番剧展示 HTML
	// Web: GET /api/mikan/bangumi/coverflow?year=2026&seasonStr=春
	mux.HandleFunc("/api/mikan/bangumi/coverflow", enableCors(handler.GetBangumiCoverFlowByDayOfWeek))
	mux.HandleFunc("/api/mikan/bangumi/page", enableCors(handler.GetMikanBangumiPage))

	// 5. 更新番剧过滤条件
	// Web: POST /api/bangumi/filters
	mux.HandleFunc("/api/bangumi/filters", enableCors(handler.UpdateAnimeFilters))

	// 6. 配置管理
	// Web: GET/POST /api/config
	mux.HandleFunc("/api/config", enableCors(handler.HandleConfig))
	mux.HandleFunc("/api/config/open-browser", enableCors(handler.HandleOpenBrowserOnStartup))
	mux.HandleFunc("/api/update/check", enableCors(handler.HandleUpdateCheck))
	mux.HandleFunc("/api/update/start", enableCors(handler.HandleUpdateStart))
	mux.HandleFunc("/api/update/skip", enableCors(handler.HandleSkipUpdateVersion))

	mux.HandleFunc("/api/logs/content", enableCors(handler.GetLogContent))
	mux.HandleFunc("/api/logs/clear", enableCors(handler.ClearLogContent))

	// 7. 下载管理
	// Web: POST /api/download
	mux.HandleFunc("/api/download", enableCors(handler.DownloadEpisode))

	// Web: POST /api/download/status
	mux.HandleFunc("/api/download/status", enableCors(handler.GetDownloadStatus))

	// Web: GET /api/downloads
	mux.HandleFunc("/api/downloads", enableCors(handler.GetDownloads))

	// Web: POST /api/download/control
	mux.HandleFunc("/api/download/control", enableCors(handler.ControlDownload))

	// Web: POST /api/download/limit
	mux.HandleFunc("/api/download/limit", enableCors(handler.SetSpeedLimit))

	// Web: POST /api/download/max-concurrent
	mux.HandleFunc("/api/download/max-concurrent", enableCors(handler.SetMaxConcurrentDownloads))

	// Web: POST /api/download/auto
	mux.HandleFunc("/api/download/auto", enableCors(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodGet {
			handler.GetAutoDownloadTasks(w, r)
		} else if r.Method == http.MethodPost {
			handler.AddAutoDownloadTask(w, r)
		} else if r.Method == http.MethodDelete {
			handler.RemoveAutoDownloadTask(w, r)
		} else {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}))

	return mux
}

// enableCors 中间件允许开发期间的跨域请求
func enableCors(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 为了开发方便，允许所有来源
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		// 处理预检请求
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}
