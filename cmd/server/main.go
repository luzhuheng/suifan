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
	// 初始化应用程序上下文
	app.Startup(context.Background())

	// 初始化 HTTP 服务器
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
