package core

import (
	"anime-rss-downloader/app/models"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

const updateCheckTimeout = 20 * time.Second
const updateDownloadTimeout = 10 * time.Minute

type UpdateService struct {
	httpClient     *http.Client
	appDir         string
	currentVersion string
	currentRaw     string
	targetOS       string
	targetArch     string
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
	raw := strings.TrimSpace(currentVersion)
	if raw == "" {
		raw = "0.0.0"
	}
	version := normalizeVersion(raw)
	if version == "" {
		version = "0.0.0"
	}
	targetOS, targetArch := resolveTargetPlatform(raw)
	return &UpdateService{
		httpClient: &http.Client{
			Timeout: updateCheckTimeout,
		},
		appDir:         appDir,
		currentVersion: version,
		currentRaw:     raw,
		targetOS:       targetOS,
		targetArch:     targetArch,
	}
}

func (s *UpdateService) Check(config *models.Config) (*models.UpdateInfo, error) {
	selectedSource := strings.ToLower(strings.TrimSpace(config.UpdateSource))
	if selectedSource == "" {
		selectedSource = "github"
	}
	log.Printf("更新检查开始: current=%s selected_source=%s skipped=%s", s.currentVersion, selectedSource, strings.TrimSpace(config.SkippedUpdateVersion))
	info := &models.UpdateInfo{
		CurrentVersion: s.currentRaw,
	}

	allCandidates := map[string]struct {
		source string
		url    string
	}{
		"github": {source: "github", url: DefaultGithubLatestReleaseAPI},
		"gitee":  {source: "gitee", url: DefaultGiteeLatestReleaseAPI},
	}
	candidate, ok := allCandidates[selectedSource]
	if !ok {
		log.Printf("更新检查发现未知更新源配置，回退到 github: selected=%s", selectedSource)
		selectedSource = "github"
		candidate = allCandidates[selectedSource]
	}
	candidates := []struct {
		source string
		url    string
	}{candidate}

	var best *models.UpdateInfo
	for _, item := range candidates {
		if item.url == "" {
			log.Printf("更新检查跳过空更新源: source=%s", item.source)
			continue
		}
		log.Printf("更新检查请求更新源: source=%s url=%s", item.source, item.url)
		candidate, err := s.checkOne(item.source, item.url)
		if err != nil {
			log.Printf("更新检查更新源失败: source=%s err=%v", item.source, err)
			continue
		}
		log.Printf("更新检查更新源成功: source=%s latest=%s has_update=%v asset=%s", item.source, candidate.LatestVersion, candidate.HasUpdate, candidate.AssetName)
		if best == nil || compareVersions(candidate.LatestVersion, best.LatestVersion) > 0 {
			best = candidate
		}
	}

	if best == nil {
		log.Printf("更新检查结束: 无可用更新源")
		info.Source = selectedSource
		info.Message = "所选更新源不可访问"
		return info, nil
	}

	best.CurrentVersion = s.currentRaw
	best.IsSkipped = config.SkippedUpdateVersion != "" && normalizeVersion(config.SkippedUpdateVersion) == normalizeVersion(best.LatestVersion)
	if best.IsSkipped {
		best.HasUpdate = false
		best.Message = "该版本已被跳过提醒"
	}
	log.Printf("更新检查结束: current=%s latest=%s has_update=%v skipped=%v source=%s", best.CurrentVersion, best.LatestVersion, best.HasUpdate, best.IsSkipped, best.Source)
	return best, nil
}

func (s *UpdateService) checkOne(source string, apiURL string) (*models.UpdateInfo, error) {
	log.Printf("更新源请求开始: source=%s url=%s", source, apiURL)
	req, err := http.NewRequest(http.MethodGet, apiURL, nil)
	if err != nil {
		log.Printf("更新源请求创建失败: source=%s err=%v", source, err)
		return nil, err
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "suifan-updater")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		log.Printf("更新源请求失败: source=%s err=%v", source, err)
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("更新源响应异常: source=%s status=%d", source, resp.StatusCode)
		return nil, fmt.Errorf("status %d", resp.StatusCode)
	}
	log.Printf("更新源响应成功: source=%s status=%d", source, resp.StatusCode)

	var payload releasePayload
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		log.Printf("更新源解析失败: source=%s err=%v", source, err)
		return nil, err
	}

	latest := normalizeVersion(payload.TagName)
	if latest == "" {
		log.Printf("更新源版本无效: source=%s raw_tag=%s", source, payload.TagName)
		return nil, fmt.Errorf("invalid latest version")
	}

	assetName, downloadURL := pickAssetForPlatform(payload.Assets, s.targetOS, s.targetArch)
	if downloadURL == "" {
		log.Printf("更新源缺少可用安装包: source=%s assets=%d", source, len(payload.Assets))
		return nil, fmt.Errorf("no %s/%s asset in release", s.targetOS, s.targetArch)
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
	log.Printf("开始执行更新: current=%s", s.currentVersion)
	if runtime.GOOS != "windows" {
		log.Printf("开始执行更新失败: 非 windows 系统 os=%s", runtime.GOOS)
		return "", fmt.Errorf("当前系统不支持自动更新")
	}

	info, err := s.Check(config)
	if err != nil {
		log.Printf("开始执行更新失败: 更新检查报错 err=%v", err)
		return "", err
	}
	if !info.HasUpdate {
		log.Printf("开始执行更新取消: 没有可更新版本 latest=%s message=%s", info.LatestVersion, info.Message)
		return "", fmt.Errorf("没有可更新版本")
	}
	if info.DownloadURL == "" || info.AssetName == "" {
		log.Printf("开始执行更新失败: 更新资源不可用 latest=%s", info.LatestVersion)
		return "", fmt.Errorf("更新资源不可用")
	}

	updateDir := filepath.Join(s.appDir, "updates")
	if err := os.MkdirAll(updateDir, 0755); err != nil {
		log.Printf("开始执行更新失败: 创建更新目录失败 dir=%s err=%v", updateDir, err)
		return "", err
	}
	log.Printf("开始执行更新: 更新目录=%s", updateDir)

	tmpPath := filepath.Join(updateDir, info.AssetName)
	if err := s.downloadFile(info.DownloadURL, tmpPath); err != nil {
		log.Printf("开始执行更新失败: 下载更新包失败 url=%s err=%v", info.DownloadURL, err)
		return "", err
	}
	log.Printf("开始执行更新: 更新包下载成功 file=%s", tmpPath)

	currentExe, err := os.Executable()
	if err != nil {
		log.Printf("开始执行更新失败: 获取当前可执行文件失败 err=%v", err)
		return "", err
	}
	currentExe, err = filepath.Abs(currentExe)
	if err != nil {
		log.Printf("开始执行更新失败: 解析当前可执行文件绝对路径失败 err=%v", err)
		return "", err
	}
	log.Printf("开始执行更新: 当前可执行文件=%s", currentExe)

	if !strings.EqualFold(filepath.Ext(currentExe), ".exe") {
		log.Printf("开始执行更新失败: 当前文件不是 exe file=%s", currentExe)
		return "", fmt.Errorf("当前运行文件不是 exe，无法自动替换")
	}
	if !strings.EqualFold(filepath.Ext(tmpPath), ".exe") {
		log.Printf("开始执行更新失败: 更新包不是 exe file=%s", tmpPath)
		return "", fmt.Errorf("更新文件不是 exe，无法自动替换")
	}

	if err := launchWindowsUpdater(currentExe, tmpPath, updateDir); err != nil {
		log.Printf("开始执行更新失败: 启动更新脚本失败 err=%v", err)
		return "", err
	}
	log.Printf("开始执行更新成功: 即将更新到版本=%s", info.LatestVersion)
	return info.LatestVersion, nil
}

func (s *UpdateService) downloadFile(downloadURL string, savePath string) error {
	log.Printf("下载更新包开始: url=%s save_path=%s", downloadURL, savePath)
	req, err := http.NewRequest(http.MethodGet, downloadURL, nil)
	if err != nil {
		log.Printf("下载更新包失败: 创建请求失败 err=%v", err)
		return err
	}
	req.Header.Set("User-Agent", "suifan-updater")

	downloadClient := &http.Client{
		Timeout: updateDownloadTimeout,
	}
	resp, err := downloadClient.Do(req)
	if err != nil {
		log.Printf("下载更新包失败: 请求失败 err=%v", err)
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		log.Printf("下载更新包失败: 响应状态异常 status=%d", resp.StatusCode)
		return fmt.Errorf("download failed: status %d", resp.StatusCode)
	}

	f, err := os.Create(savePath)
	if err != nil {
		log.Printf("下载更新包失败: 创建文件失败 path=%s err=%v", savePath, err)
		return err
	}
	defer f.Close()

	size, err := io.Copy(f, resp.Body)
	if err != nil {
		log.Printf("下载更新包失败: 写入文件失败 err=%v", err)
		return err
	}
	log.Printf("下载更新包完成: bytes=%d path=%s", size, savePath)
	return err
}

func launchWindowsUpdater(targetExe string, sourceExe string, workDir string) error {
	log.Printf("启动更新脚本: target=%s source=%s work_dir=%s", targetExe, sourceExe, workDir)
	scriptPath := filepath.Join(workDir, "update_apply.ps1")
	targetEscaped := strings.ReplaceAll(targetExe, "'", "''")
	sourceEscaped := strings.ReplaceAll(sourceExe, "'", "''")
	script := "$target = '" + targetEscaped + "'\n" +
		"$source = '" + sourceEscaped + "'\n" +
		"$targetDir = Split-Path -Parent $target\n" +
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
		"  Start-Process -FilePath $target -WorkingDirectory $targetDir\n" +
		"}\n"

	if err := os.WriteFile(scriptPath, []byte(script), 0644); err != nil {
		log.Printf("启动更新脚本失败: 写入脚本失败 script=%s err=%v", scriptPath, err)
		return err
	}

	cmd := exec.Command("powershell", "-NoProfile", "-ExecutionPolicy", "Bypass", "-File", scriptPath)
	cmd.Dir = workDir
	if err := cmd.Start(); err != nil {
		log.Printf("启动更新脚本失败: 启动进程失败 err=%v", err)
		return err
	}
	log.Printf("启动更新脚本成功: script=%s pid=%d", scriptPath, cmd.Process.Pid)
	return nil
}

func pickAssetForPlatform(assets []releaseAsset, targetOS string, targetArch string) (string, string) {
	if len(assets) == 0 {
		return "", ""
	}
	osNeedle := strings.ToLower(strings.TrimSpace(targetOS))
	archNeedle := strings.ToLower(strings.TrimSpace(targetArch))
	extNeedle := ""
	if osNeedle == "windows" {
		extNeedle = ".exe"
	}

	for _, asset := range assets {
		nameLower := strings.ToLower(asset.Name)
		if osNeedle != "" && !strings.Contains(nameLower, osNeedle) {
			continue
		}
		if archNeedle != "" && !strings.Contains(nameLower, archNeedle) {
			continue
		}
		if extNeedle != "" && !strings.HasSuffix(nameLower, extNeedle) {
			continue
		}
		return asset.Name, asset.BrowserDownloadURL
	}
	for _, asset := range assets {
		nameLower := strings.ToLower(asset.Name)
		if osNeedle != "" && !strings.Contains(nameLower, osNeedle) {
			continue
		}
		if extNeedle != "" && !strings.HasSuffix(nameLower, extNeedle) {
			continue
		}
		if archNeedle == "" || strings.Contains(nameLower, archNeedle) {
			return asset.Name, asset.BrowserDownloadURL
		}
	}
	for _, asset := range assets {
		nameLower := strings.ToLower(asset.Name)
		if extNeedle != "" && !strings.HasSuffix(nameLower, extNeedle) {
			continue
		}
		if osNeedle != "" && !strings.Contains(nameLower, osNeedle) {
			continue
		}
		if archNeedle != "" && !strings.Contains(nameLower, archNeedle) {
			continue
		}
		return asset.Name, asset.BrowserDownloadURL
	}
	for _, asset := range assets {
		nameLower := strings.ToLower(asset.Name)
		if extNeedle != "" && strings.HasSuffix(nameLower, extNeedle) {
			return asset.Name, asset.BrowserDownloadURL
		}
	}
	return "", ""
}

func resolveTargetPlatform(version string) (string, string) {
	baseOS := strings.ToLower(strings.TrimSpace(runtime.GOOS))
	baseArch := strings.ToLower(strings.TrimSpace(runtime.GOARCH))
	raw := strings.TrimSpace(version)
	parts := strings.SplitN(raw, "+", 2)
	if len(parts) != 2 {
		return baseOS, baseArch
	}
	platform := strings.ToLower(strings.TrimSpace(parts[1]))
	platformParts := strings.SplitN(platform, "-", 2)
	if len(platformParts) != 2 {
		return baseOS, baseArch
	}
	parsedOS := strings.TrimSpace(platformParts[0])
	parsedArch := strings.TrimSpace(platformParts[1])
	if parsedOS == "" || parsedArch == "" {
		return baseOS, baseArch
	}
	return parsedOS, parsedArch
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
