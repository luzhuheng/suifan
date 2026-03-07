//go:build windows

package main

import (
	"context"
	"fmt"
	"log"
	"net"
	"net/http"
	"os/exec"
	"sync"
	"time"

	"github.com/getlantern/systray"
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

func runApp(handler http.Handler, port string, openBrowserOnStartup bool) {
	controller := newServerController(handler, port)
	accessURL := fmt.Sprintf("http://localhost%s", port)

	onReady := func() {
		systray.SetTitle("Suifan")
		systray.SetTooltip("Suifan 后台服务")

		startItem := systray.AddMenuItem("启动服务", "启动后端与网页服务")
		stopItem := systray.AddMenuItem("停止服务", "停止后端与网页服务")
		openItem := systray.AddMenuItem("打开网页", "在浏览器打开界面")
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
