package web

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"

	"anime-rss-downloader/app/api"
)

// Handler handles HTTP requests
type Handler struct {
	app *api.App
}

// NewHandler creates a new HTTP handler
func NewHandler(app *api.App) *Handler {
	return &Handler{app: app}
}

// AddBangumiSubscription handles adding a Bangumi subscription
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

// GetAnimeList handles getting the anime list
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

// AddSubscription handles legacy subscription add
// GET /api/add
func (h *Handler) AddSubscription(w http.ResponseWriter, r *http.Request) {
	url := r.URL.Query().Get("url")
	if url == "" {
		fmt.Fprintf(w, "URL required")
		return
	}
	result := h.app.AddSubscription(url)
	fmt.Fprint(w, result)
}
