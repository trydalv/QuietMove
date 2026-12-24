//go:build windows || (darwin && cgo)

package main

import (
	"fmt"
	"net"
	"net/http"
	"time"

	"fyne.io/systray"
)

const trayAvailable = true

func (w *workspace) engineLabel() string {
	w.mu.Lock()
	defer w.mu.Unlock()
	switch w.status.State {
	case "ready":
		return "Stockfish ready"
	case "working":
		return "Setting up Stockfish…"
	default:
		return "Stockfish offline"
	}
}

func desktop(server *http.Server, ln net.Listener, w *workspace, url string) error {
	result := make(chan error, 1)
	go func() { result <- server.Serve(ln) }()
	open := func() {
		if err := openURL(url); err != nil {
			showError(fmt.Sprintf("Open %s in your browser.\n%v", url, err))
		}
	}
	var serveErr error
	stopped := make(chan struct{})
	systray.Run(func() {
		systray.SetIcon(trayIcon)
		systray.SetTooltip("Quiet Move " + version)
		launch := systray.AddMenuItem("Open Quiet Move", "")
		label := w.engineLabel()
		status := systray.AddMenuItem(label, "")
		status.Disable()
		systray.AddMenuItem("Quiet Move "+version, "").Disable()
		systray.AddSeparator()
		quit := systray.AddMenuItem("Quit Quiet Move", "")
		go open()
		go func() {
			defer close(stopped)
			ticker := time.NewTicker(time.Second)
			defer ticker.Stop()
			defer systray.Quit()
			for {
				select {
				case <-launch.ClickedCh:
					go open()
				case <-ticker.C:
					if next := w.engineLabel(); next != label {
						label = next
						status.SetTitle(label)
					}
				case <-quit.ClickedCh:
					return
				case serveErr = <-result:
					return
				}
			}
		}()
	}, func() { server.Close() })
	server.Close()
	w.mu.Lock()
	if w.cancel != nil {
		w.cancel()
	}
	w.mu.Unlock()
	<-stopped
	if serveErr == http.ErrServerClosed {
		return nil
	}
	return serveErr
}
