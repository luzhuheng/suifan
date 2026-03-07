package main

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"path"
	"strings"

	"anime-rss-downloader/app/api"
	"anime-rss-downloader/app/web"
	"anime-rss-downloader/frontend"
)

func main() {
	hideStartupWindow()

	app := api.NewApp()
	// 初始化应用程序上下文
	app.Startup(context.Background())

	mux, err := buildHTTPMux(app)
	if err != nil {
		log.Fatal(err)
	}

	port := ":8080"
	fmt.Printf("Server running on http://localhost%s\n", port)
	fmt.Println("Endpoints:")
	fmt.Println("  POST /api/subscriptions/bangumi")
	fmt.Println("  GET  /api/bangumi/list")
	fmt.Println("  GET  /")

	runApp(mux, port, app.GetOpenBrowserOnStartup())
}

func buildHTTPMux(app *api.App) (http.Handler, error) {
	apiMux := web.NewServer(app)
	assets, err := fs.Sub(frontend.Dist, "dist")
	if err != nil {
		return nil, err
	}

	fileServer := http.FileServer(http.FS(assets))
	mux := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") || r.URL.Path == "/api" {
			apiMux.ServeHTTP(w, r)
			return
		}

		requestPath := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if requestPath == "" || requestPath == "." {
			requestPath = "index.html"
		}

		if _, statErr := fs.Stat(assets, requestPath); statErr == nil {
			fileServer.ServeHTTP(w, r)
			return
		}

		fallbackReq := r.Clone(r.Context())
		fallbackReq.URL.Path = "/index.html"
		fileServer.ServeHTTP(w, fallbackReq)
	})

	return mux, nil
}
