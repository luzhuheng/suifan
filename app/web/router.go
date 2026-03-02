package web

import (
	"anime-rss-downloader/app/api"
	"net/http"
)

// NewServer creates a new HTTP server mux with routes configured
func NewServer(app *api.App) http.Handler {
	handler := NewHandler(app)
	mux := http.NewServeMux()

	// 1. Add Bangumi Subscription
	// Web: POST /api/subscriptions/bangumi (body: { url: string })
	mux.HandleFunc("/api/subscriptions/bangumi", enableCors(handler.AddBangumiSubscription))

	// 2. Get Anime List
	// Web: GET /api/bangumi/list?page=1&pageSize=10
	mux.HandleFunc("/api/bangumi/list", enableCors(handler.GetAnimeList))

	// 3. Simple Add Subscription (Legacy/CLI usage)
	mux.HandleFunc("/api/add", enableCors(handler.AddSubscription))

	// 4. Config Management
	// Web: GET/POST /api/config
	mux.HandleFunc("/api/config", enableCors(handler.HandleConfig))

	return mux
}

// enableCors middleware to allow cross-origin requests during development
func enableCors(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Allow all origins for development convenience
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "POST, GET, OPTIONS, PUT, DELETE")
		w.Header().Set("Access-Control-Allow-Headers", "Accept, Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization")

		// Handle preflight requests
		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		next(w, r)
	}
}
