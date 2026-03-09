//go:build windows

package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"image"
	"image/png"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"time"

	"github.com/getlantern/systray"
	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
)

type serverController struct {
	mu      sync.Mutex
	handler http.Handler
	port    string
	server  *http.Server
	running bool
}

func newServerController(handler http.Handler, port string) *serverController {
	return &serverController{
		handler: handler,
		port:    port,
	}
}

func (c *serverController) start() error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.running {
		return nil
	}

	ln, err := net.Listen("tcp", c.port)
	if err != nil {
		return err
	}

	srv := &http.Server{Handler: c.handler}
	c.server = srv
	c.running = true

	go func() {
		err := srv.Serve(ln)
		c.mu.Lock()
		c.running = false
		c.server = nil
		c.mu.Unlock()
		if err != nil && err != http.ErrServerClosed {
			log.Printf("server error: %v", err)
		}
	}()

	return nil
}

func (c *serverController) stop() error {
	c.mu.Lock()
	if !c.running || c.server == nil {
		c.mu.Unlock()
		return nil
	}
	srv := c.server
	c.mu.Unlock()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	return srv.Shutdown(ctx)
}

func (c *serverController) isRunning() bool {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.running
}

func openBrowser(url string) {
	_ = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
}

func checkUpdateFromLocalAPI(baseURL string) (bool, error) {
	resp, err := http.Get(baseURL + "/api/update/check")
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return false, fmt.Errorf("status %d", resp.StatusCode)
	}

	var payload struct {
		HasUpdate     bool   `json:"hasUpdate"`
		IsSkipped     bool   `json:"isSkipped"`
		LatestVersion string `json:"latestVersion"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&payload); err != nil {
		return false, err
	}
	if payload.HasUpdate && !payload.IsSkipped {
		log.Printf("发现新版本: %s", payload.LatestVersion)
		return true, nil
	}
	return false, nil
}

func startUpdateFromLocalAPI(baseURL string) error {
	resp, err := http.Post(baseURL+"/api/update/start", "application/json", nil)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("status %d", resp.StatusCode)
	}
	return nil
}

func isICO(data []byte) bool {
	return len(data) >= 4 && data[0] == 0 && data[1] == 0 && data[2] == 1 && data[3] == 0
}

func isSVG(data []byte) bool {
	return bytes.Contains(bytes.ToLower(data), []byte("<svg"))
}

func pngToICO(pngData []byte) ([]byte, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(pngData))
	if err != nil {
		return nil, err
	}
	if format != "png" {
		return nil, fmt.Errorf("unsupported icon format: %s", format)
	}
	if cfg.Width <= 0 || cfg.Height <= 0 {
		return nil, fmt.Errorf("invalid icon size: %dx%d", cfg.Width, cfg.Height)
	}

	width := byte(cfg.Width)
	if cfg.Width >= 256 {
		width = 0
	}
	height := byte(cfg.Height)
	if cfg.Height >= 256 {
		height = 0
	}

	icoData := make([]byte, 22+len(pngData))
	binary.LittleEndian.PutUint16(icoData[0:2], 0)
	binary.LittleEndian.PutUint16(icoData[2:4], 1)
	binary.LittleEndian.PutUint16(icoData[4:6], 1)
	icoData[6] = width
	icoData[7] = height
	icoData[8] = 0
	icoData[9] = 0
	binary.LittleEndian.PutUint16(icoData[10:12], 1)
	binary.LittleEndian.PutUint16(icoData[12:14], 32)
	binary.LittleEndian.PutUint32(icoData[14:18], uint32(len(pngData)))
	binary.LittleEndian.PutUint32(icoData[18:22], 22)
	copy(icoData[22:], pngData)
	return icoData, nil
}

func svgToPNG(svgData []byte) ([]byte, error) {
	icon, err := oksvg.ReadIconStream(bytes.NewReader(svgData))
	if err != nil {
		return nil, err
	}

	size := 256
	rgba := image.NewRGBA(image.Rect(0, 0, size, size))
	icon.SetTarget(0, 0, float64(size), float64(size))
	scanner := rasterx.NewScannerGV(size, size, rgba, rgba.Bounds())
	dasher := rasterx.NewDasher(size, size, scanner)
	icon.Draw(dasher, 1.0)

	var pngBuffer bytes.Buffer
	if err := png.Encode(&pngBuffer, rgba); err != nil {
		return nil, err
	}
	return pngBuffer.Bytes(), nil
}

func normalizeTrayIcon(iconData []byte) ([]byte, error) {
	if isICO(iconData) {
		return iconData, nil
	}
	if isSVG(iconData) {
		pngData, err := svgToPNG(iconData)
		if err != nil {
			return nil, err
		}
		return pngToICO(pngData)
	}
	return pngToICO(iconData)
}

func loadTrayIcon() ([]byte, error) {
	wd, wdErr := os.Getwd()
	execPath, execErr := os.Executable()
	if execErr != nil {
		return nil, execErr
	}

	execDir := filepath.Dir(execPath)
	candidates := []string{
		filepath.Join(wd, "图标.png"),
		filepath.Join(wd, "图标.svg"),
		filepath.Join(wd, "图标.ico"),
		filepath.Join(execDir, "图标.png"),
		filepath.Join(execDir, "图标.svg"),
		filepath.Join(execDir, "图标.ico"),
		filepath.Join(filepath.Dir(execDir), "图标.png"),
		filepath.Join(filepath.Dir(execDir), "图标.svg"),
		filepath.Join(filepath.Dir(execDir), "图标.ico"),
	}

	var lastErr error
	for _, iconPath := range candidates {
		iconData, err := os.ReadFile(iconPath)
		if err != nil {
			lastErr = err
			continue
		}
		normalizedData, normalizeErr := normalizeTrayIcon(iconData)
		if normalizeErr == nil {
			return normalizedData, nil
		}
		lastErr = normalizeErr
	}

	if lastErr != nil {
		return nil, lastErr
	}
	if wdErr != nil {
		return nil, wdErr
	}
	return nil, os.ErrNotExist
}

func runApp(handler http.Handler, port string, openBrowserOnStartup bool) {
	controller := newServerController(handler, port)
	accessURL := fmt.Sprintf("http://localhost%s", port)

	onReady := func() {
		systray.SetTitle("Suifan")
		systray.SetTooltip("Suifan 后台服务")
		if iconData, err := loadTrayIcon(); err == nil {
			systray.SetIcon(iconData)
		} else {
			log.Printf("load tray icon error: %v", err)
		}

		startItem := systray.AddMenuItem("启动服务", "启动后端与网页服务")
		stopItem := systray.AddMenuItem("停止服务", "停止后端与网页服务")
		openItem := systray.AddMenuItem("打开网页", "在浏览器打开界面")
		checkUpdateItem := systray.AddMenuItem("检查更新", "检测是否有新版本")
		updateNowItem := systray.AddMenuItem("立即更新", "下载并更新到新版本")
		systray.AddSeparator()
		exitItem := systray.AddMenuItem("退出", "退出程序")

		if err := controller.start(); err != nil {
			log.Printf("start error: %v", err)
		}
		if openBrowserOnStartup {
			openBrowser(accessURL)
		}

		updateMenu := func() {
			if controller.isRunning() {
				startItem.Disable()
				stopItem.Enable()
			} else {
				startItem.Enable()
				stopItem.Disable()
			}
		}
		updateMenu()

		go func() {
			for {
				select {
				case <-startItem.ClickedCh:
					if err := controller.start(); err != nil {
						log.Printf("start error: %v", err)
					}
					updateMenu()
				case <-stopItem.ClickedCh:
					if err := controller.stop(); err != nil {
						log.Printf("stop error: %v", err)
					}
					updateMenu()
				case <-openItem.ClickedCh:
					openBrowser(accessURL)
				case <-checkUpdateItem.ClickedCh:
					hasUpdate, err := checkUpdateFromLocalAPI(accessURL)
					if err != nil {
						log.Printf("check update error: %v", err)
					} else if hasUpdate {
						log.Printf("请在网页端确认更新，或点击托盘“立即更新”")
					} else {
						log.Printf("当前已是最新版本")
					}
				case <-updateNowItem.ClickedCh:
					if err := startUpdateFromLocalAPI(accessURL); err != nil {
						log.Printf("start update error: %v", err)
					}
				case <-exitItem.ClickedCh:
					_ = controller.stop()
					systray.Quit()
					return
				}
			}
		}()
	}

	onExit := func() {
		_ = controller.stop()
	}

	systray.Run(onReady, onExit)
}
