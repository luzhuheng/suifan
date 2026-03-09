package core

import (
	"anime-rss-downloader/app/models"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

type UpdateService struct {
	httpClient     *http.Client
	appDir         string
	currentVersion string
}

type releaseAsset struct {
	Name               string `json:"name"`
	BrowserDownloadURL string `json:"browser_download_url"`
}

type releasePayload struct {
	TagName     string         `json:"tag_name"`
	Body        string         `json:"body"`
	PublishedAt string         `json:"published_at"`
	Assets      []releaseAsset `json:"assets"`
}

func NewUpdateService(appDir string, currentVersion string) *UpdateService {
	version := normalizeVersion(currentVersion)
	if version == "" {
		version = "0.0.0"
	}
	return &UpdateService{
		httpClient: &http.Client{
			Timeout: 20 * time.Second,
		},
		appDir:         appDir,
		currentVersion: version,
	}
}

func (s *UpdateService) Check(config *models.Config) (*models.UpdateInfo, error) {
	info := &models.UpdateInfo{
		CurrentVersion: s.currentVersion,
	}

	candidates := []struct {
		source string
		url    string
	}{
		{source: "github", url: strings.TrimSpace(config.GithubLatestReleaseAPI)},
		{source: "gitee", url: strings.TrimSpace(config.GiteeLatestReleaseAPI)},
	}

	var best *models.UpdateInfo
	for _, item := range candidates {
		if item.url == "" {
			continue
		}
		candidate, err := s.checkOne(item.source, item.url)
		if err != nil {
			continue
		}
		if best == nil || compareVersions(candidate.LatestVersion, best.LatestVersion) > 0 {
			best = candidate
		}
	}

	if best == nil {
		info.Message = "未配置可用的更新源，或更新源不可访问"
		return info, nil
	}

	best.CurrentVersion = s.currentVersion
	best.IsSkipped = config.SkippedUpdateVersion != "" && normalizeVersion(config.SkippedUpdateVersion) == normalizeVersion(best.LatestVersion)
	if best.IsSkipped {
		best.HasUpdate = false
		best.Message = "该版本已被跳过提醒"
	}
	return best, nil
}

func (s *UpdateService) checkOne(source string, apiURL string) (*models.UpdateInfo, error) {
	req, err := http.NewRequest(http.MethodGet, apiURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "suifan-updater")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}

	var payload releasePayload
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return nil, err
	}

	latest := normalizeVersion(payload.TagName)
	if latest == "" {
		return nil, fmt.Errorf("invalid latest version")
	}

	assetName, downloadURL := pickWindowsAsset(payload.Assets)
	if downloadURL == "" {
		return nil, fmt.Errorf("no windows asset in release")
	}

	hasUpdate := compareVersions(latest, s.currentVersion) > 0
	message := "当前已是最新版本"
	if hasUpdate {
		message = "检测到新版本"
	}

	return &models.UpdateInfo{
		LatestVersion: latest,
		HasUpdate:     hasUpdate,
		Source:        source,
		DownloadURL:   downloadURL,
		AssetName:     assetName,
		ReleaseNotes:  payload.Body,
		PublishedAt:   payload.PublishedAt,
		Message:       message,
	}, nil
}

func (s *UpdateService) StartUpdate(config *models.Config) (string, error) {
	if runtime.GOOS != "windows" {
		return "", fmt.Errorf("当前系统不支持自动更新")
	}

	info, err := s.Check(config)
	if err != nil {
		return "", err
	}
	if !info.HasUpdate {
		return "", fmt.Errorf("没有可更新版本")
	}
	if info.DownloadURL == "" || info.AssetName == "" {
		return "", fmt.Errorf("更新资源不可用")
	}

	updateDir := filepath.Join(s.appDir, "updates")
	if err := os.MkdirAll(updateDir, 0755); err != nil {
		return "", err
	}

	tmpPath := filepath.Join(updateDir, info.AssetName)
	if err := s.downloadFile(info.DownloadURL, tmpPath); err != nil {
		return "", err
	}

	currentExe, err := os.Executable()
	if err != nil {
		return "", err
	}
	currentExe, err = filepath.Abs(currentExe)
	if err != nil {
		return "", err
	}

	if !strings.EqualFold(filepath.Ext(currentExe), ".exe") {
		return "", fmt.Errorf("当前运行文件不是 exe，无法自动替换")
	}
	if !strings.EqualFold(filepath.Ext(tmpPath), ".exe") {
		return "", fmt.Errorf("更新文件不是 exe，无法自动替换")
	}

	if err := launchWindowsUpdater(currentExe, tmpPath, updateDir); err != nil {
		return "", err
	}
	return info.LatestVersion, nil
}

func (s *UpdateService) downloadFile(downloadURL string, savePath string) error {
	req, err := http.NewRequest(http.MethodGet, downloadURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "suifan-updater")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("download failed: status %d", resp.StatusCode)
	}

	f, err := os.Create(savePath)
	if err != nil {
		return err
	}
	defer f.Close()

	_, err = io.Copy(f, resp.Body)
	return err
}

func launchWindowsUpdater(targetExe string, sourceExe string, workDir string) error {
	scriptPath := filepath.Join(workDir, "update_apply.ps1")
	targetEscaped := strings.ReplaceAll(targetExe, "'", "''")
	sourceEscaped := strings.ReplaceAll(sourceExe, "'", "''")
	script := "$target = '" + targetEscaped + "'\n" +
		"$source = '" + sourceEscaped + "'\n" +
		"$ok = $false\n" +
		"Start-Sleep -Milliseconds 1200\n" +
		"for ($i = 0; $i -lt 120; $i++) {\n" +
		"  try {\n" +
		"    Copy-Item -Path $source -Destination $target -Force\n" +
		"    $ok = $true\n" +
		"    break\n" +
		"  } catch {\n" +
		"    Start-Sleep -Milliseconds 500\n" +
		"  }\n" +
		"}\n" +
		"if ($ok) {\n" +
		"  Start-Process -FilePath $target\n" +
		"}\n"

	if err := os.WriteFile(scriptPath, []byte(script), 0644); err != nil {
		return err
	}

	cmd := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", scriptPath)
	cmd.Dir = workDir
	return cmd.Start()
}

func pickWindowsAsset(assets []releaseAsset) (string, string) {
	if len(assets) == 0 {
		return "", ""
	}

	for _, asset := range assets {
		nameLower := strings.ToLower(asset.Name)
		if strings.HasSuffix(nameLower, ".exe") && (strings.Contains(nameLower, "windows") || strings.Contains(nameLower, "win")) {
			return asset.Name, asset.BrowserDownloadURL
		}
	}
	for _, asset := range assets {
		nameLower := strings.ToLower(asset.Name)
		if strings.HasSuffix(nameLower, ".exe") {
			return asset.Name, asset.BrowserDownloadURL
		}
	}
	return "", ""
}

func normalizeVersion(v string) string {
	trimmed := strings.TrimSpace(v)
	trimmed = strings.TrimPrefix(trimmed, "v")
	trimmed = strings.TrimPrefix(trimmed, "V")
	parts := strings.Split(trimmed, ".")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		part = strings.TrimSpace(part)
		if part == "" {
			break
		}
		digits := part
		for i, ch := range part {
			if ch < '0' || ch > '9' {
				digits = part[:i]
				break
			}
		}
		if digits == "" {
			break
		}
		num, err := strconv.Atoi(digits)
		if err != nil {
			break
		}
		out = append(out, strconv.Itoa(num))
	}
	if len(out) == 0 {
		return ""
	}
	return strings.Join(out, ".")
}

func compareVersions(a string, b string) int {
	na := normalizeVersion(a)
	nb := normalizeVersion(b)
	if na == "" && nb == "" {
		return 0
	}
	if na == "" {
		return -1
	}
	if nb == "" {
		return 1
	}

	pa := strings.Split(na, ".")
	pb := strings.Split(nb, ".")
	maxLen := len(pa)
	if len(pb) > maxLen {
		maxLen = len(pb)
	}
	for i := 0; i < maxLen; i++ {
		va := 0
		vb := 0
		if i < len(pa) {
			va, _ = strconv.Atoi(pa[i])
		}
		if i < len(pb) {
			vb, _ = strconv.Atoi(pb[i])
		}
		if va > vb {
			return 1
		}
		if va < vb {
			return -1
		}
	}
	return 0
}
