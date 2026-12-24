package main

import (
	_ "embed"
	"path/filepath"
	"runtime"
	"time"

	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed icons/logo.png
var appIcon []byte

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

func desktop(w *workspace, data string) error {
	var window *application.WebviewWindow
	show := func() {
		if window == nil {
			return
		}
		window.Show()
		if window.IsMinimised() {
			window.UnMinimise()
		}
		window.Focus()
	}
	h := w.handler()
	var app *application.App
	choose := func(name string) (string, error) {
		return app.Dialog.SaveFile().AttachToWindow(window).SetFilename(name).
			AddFilter("Quiet Move export", "*"+filepath.Ext(name)).CanCreateDirectories(true).PromptForSingleSelection()
	}
	done := make(chan struct{})
	app = application.New(application.Options{
		Name: "Quiet Move", Icon: appIcon, Description: "Local chess analysis",
		Assets:         application.AssetOptions{Handler: desktopAssets(h, choose)},
		SingleInstance: &application.SingleInstanceOptions{UniqueID: "io.github.trydalv.quietmove", OnSecondInstanceLaunch: func(application.SecondInstanceData) { show() }},
		Windows:        application.WindowsOptions{WebviewUserDataPath: filepath.Join(data, "Desktop")},
		Mac:            application.MacOptions{ApplicationShouldTerminateAfterLastWindowClosed: true},
		Linux:          application.LinuxOptions{ApplicationID: "io.github.trydalv.quietmove"},
		OnShutdown: func() {
			close(done)
			w.mu.Lock()
			if w.cancel != nil {
				w.cancel()
			}
			w.mu.Unlock()
		},
	})
	registerStreams(app, h)
	w.start(false)
	window = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title: "Quiet Move", URL: "/", Width: 1240, Height: 900, MinWidth: 760, MinHeight: 540,
		BackgroundColour:   application.NewRGB(20, 29, 26),
		Windows:            application.WindowsWindow{Theme: application.Dark},
		ZoomControlEnabled: true,
	})
	tray := app.SystemTray.New().SetIcon(appIcon)
	tray.SetTooltip("Quiet Move " + version)
	menu := app.NewMenu()
	menu.Add("Open Quiet Move").OnClick(func(*application.Context) { show() })
	label := w.engineLabel()
	status := menu.Add(label).SetEnabled(false)
	menu.Add("Quiet Move " + version).SetEnabled(false)
	menu.AddSeparator()
	menu.Add("Quit Quiet Move").OnClick(func(*application.Context) { app.Quit() })
	tray.SetMenu(menu)
	if runtime.GOOS == "windows" {
		tray.OnClick(show)
	} else {
		tray.OnClick(tray.ShowMenu)
	}
	go func() {
		ticker := time.NewTicker(time.Second)
		defer ticker.Stop()
		for {
			select {
			case <-done:
				return
			case <-ticker.C:
				if next := w.engineLabel(); next != label {
					label = next
					status.SetLabel(label)
				}
			}
		}
	}()
	return app.Run()
}
