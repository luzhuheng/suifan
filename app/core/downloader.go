package core

import "fmt"

type DownloadManager struct {
	// 在此添加 aria2 或 torrent 客户端
}

func NewDownloadManager() *DownloadManager {
	return &DownloadManager{}
}

func (d *DownloadManager) AddDownload(magnetLink string) error {
	// 调用 aria2 或内部下载器的实现
	// 目前仅打印到控制台
	fmt.Printf("Starting download for: %s\n", magnetLink)
	return nil
}
