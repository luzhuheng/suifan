package models

type UpdateInfo struct {
	CurrentVersion string `json:"currentVersion"`
	LatestVersion  string `json:"latestVersion"`
	HasUpdate      bool   `json:"hasUpdate"`
	IsSkipped      bool   `json:"isSkipped"`
	Source         string `json:"source"`
	DownloadURL    string `json:"downloadURL"`
	AssetName      string `json:"assetName"`
	ReleaseNotes   string `json:"releaseNotes"`
	PublishedAt    string `json:"publishedAt"`
	Message        string `json:"message"`
}
