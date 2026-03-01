package core

import "fmt"

type DownloadManager struct {
	// Add aria2 or torrent client here
}

func NewDownloadManager() *DownloadManager {
	return &DownloadManager{}
}

func (d *DownloadManager) AddDownload(magnetLink string) error {
	// Implementation to call aria2 or internal downloader
	// For now, just print to console
	fmt.Printf("Starting download for: %s\n", magnetLink)
	return nil
}
