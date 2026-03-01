package main

import (
	"fmt"
	"net/http"
	"anime-rss-downloader/app/api"
)

func main() {
	app := api.NewApp()
	
	// Simple API wrapper for Headless mode
	http.HandleFunc("/api/add", func(w http.ResponseWriter, r *http.Request) {
		url := r.URL.Query().Get("url")
		if url == "" {
			fmt.Fprintf(w, "URL required")
			return
		}
		result := app.AddSubscription(url)
		fmt.Fprintf(w, result)
	})

	fmt.Println("Server running on :8080")
	fmt.Println("Use /api/add?url=RSS_URL to add subscription")
	http.ListenAndServe(":8080", nil)
}
