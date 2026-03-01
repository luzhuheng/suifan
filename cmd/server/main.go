package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"anime-rss-downloader/app/api"
	"anime-rss-downloader/app/web"
)

func main() {
	app := api.NewApp()
	// Initialize the application context
	app.Startup(context.Background())

	// Initialize the HTTP server
	mux := web.NewServer(app)

	port := ":8080"
	fmt.Printf("Server running on http://localhost%s\n", port)
	fmt.Println("Endpoints:")
	fmt.Println("  POST /api/subscriptions/bangumi")
	fmt.Println("  GET  /api/bangumi/list")
	
	if err := http.ListenAndServe(port, mux); err != nil {
		log.Fatal(err)
	}
}
