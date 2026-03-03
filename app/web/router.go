package web

import (
	"anime-rss-downloader/app/api"
	"net/http"
)

// NewServer 创建一个新的配置了路由的 HTTP 服务复用器
func NewServer(app *api.App) http.Handler {
	handler := NewHandler(app)
	mux := http.NewServeMux()

	// 1. 添加 Bangumi 订阅
	// Web: POST /api/subscriptions/bangumi (body: { url: string })
	mux.HandleFunc("/api/subscriptions/bangumi", enableCors(handler.AddBangumiSubscription))

	// 2. 获取动画列表
	// Web: GET /api/bangumi/list?page=1&pageSize=10
	mux.HandleFunc("/api/bangumi/list", enableCors(handler.GetAnimeList))

	// 3. 简单添加订阅（旧版/CLI 使用）
	mux.HandleFunc("/api/add", enableCors(handler.AddSubscription))

	// 4. 配置管理
	// Web: GET/POST /api/config
	mux.HandleFunc("/api/config", enableCors(handler.HandleConfig))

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
