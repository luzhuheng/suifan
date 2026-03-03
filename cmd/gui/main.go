package main

import (
	"anime-rss-downloader/app/api"
	"anime-rss-downloader/frontend"
	"io/fs"

	"github.com/wailsapp/wails/v2"
	"github.com/wailsapp/wails/v2/pkg/options"
	"github.com/wailsapp/wails/v2/pkg/options/assetserver"
)

func main() {
	// 创建应用程序结构体实例
	app := api.NewApp()

	assets, err := fs.Sub(frontend.Dist, "dist")
	if err != nil {
		println("Error:", err.Error())
		return
	}

	// 使用选项创建应用程序
	err = wails.Run(&options.App{
		Title:  "Anime RSS Downloader",
		Width:  1024,
		Height: 768,
		AssetServer: &assetserver.Options{
			Assets: assets,
		},
		BackgroundColour: &options.RGBA{R: 27, G: 38, B: 54, A: 1},
		OnStartup:        app.Startup,
		Bind: []interface{}{
			app,
		},
	})

	if err != nil {
		println("Error:", err.Error())
	}
}
