package main

import (
	"bytes"
	"chessgif/analysis"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"time"
)

// Set by the release build. Source runs retain project-local paths.
var version string

func main() {
	standalone := version != ""
	data := flag.String("data-dir", "", "folder for engines and cached reviews")
	path := flag.String("engine", "", "path to an existing Stockfish executable")
	port := flag.Int("port", 8080, "localhost port")
	open := flag.Bool("open", standalone, "open the default browser")
	install := flag.Bool("setup", standalone, "download missing Stockfish on supported platforms")
	flag.Parse()
	if err := launch(standalone, *data, *path, *port, *open, *install); err != nil {
		log.Println(err)
		if standalone && *open {
			showError(err.Error())
		}
		os.Exit(1)
	}
}

func launch(standalone bool, data, path string, port int, open, install bool) error {
	if data == "" && standalone {
		root, err := os.UserCacheDir()
		if err != nil {
			return err
		}
		data = filepath.Join(root, "QuietMove")
	}
	auto := standalone && open
	flag.Visit(func(f *flag.Flag) {
		if f.Name == "port" {
			auto = false
		}
	})
	portFile := filepath.Join(data, "library-port")
	remembered := false
	if auto {
		if raw, e := os.ReadFile(portFile); e == nil {
			if saved, e := strconv.Atoi(string(raw)); e == nil && saved >= 8080 && saved <= 8089 {
				port = saved
				remembered = true
			}
		}
	}
	ln, existing, err := listenLocal(port, auto)
	if err != nil {
		return fmt.Errorf("cannot start Quiet Move on port %d. Close the other instance or try another -port. %w", port, err)
	}
	if existing != "" {
		running := runningVersion(existing)
		if running != version {
			return fmt.Errorf("Quiet Move %s is already running at %s. Open that address to continue, or quit it from the tray or terminal before launching %s", running, existing, version)
		}
		log.Println("Opening Quiet Move already running at", existing)
		return openURL(existing)
	}
	defer ln.Close()
	log.Println("Quiet Move", version)
	enginePath := path
	if enginePath == "" {
		enginePath = filepath.Join(data, analysis.DefaultEnginePath())
		if runtime.GOOS == "linux" && runtime.GOARCH == "arm64" {
			if p, err := exec.LookPath("stockfish"); err == nil {
				enginePath = p
			} else if _, err := os.Stat("/usr/games/stockfish"); err == nil {
				enginePath = "/usr/games/stockfish"
			}
		}
	}
	cfg := engineStatus{App: "Quiet Move", Version: version, Engine: enginePath, Cache: filepath.Join(data, "cache"), Managed: install && path == "" && !(runtime.GOOS == "linux" && runtime.GOARCH == "arm64"), Settings: analysis.Balanced()}
	if auto {
		actual := ln.Addr().(*net.TCPAddr).Port
		if actual != port {
			cfg.Notice = fmt.Sprintf("Port %d is occupied. This temporary library on port %d is separate. Free port %d and restart to return to your usual library.", port, actual, port)
			log.Println(cfg.Notice)
		}
		if !remembered {
			if actual != port {
				cfg.Notice = fmt.Sprintf("Port %d was occupied. Quiet Move will remember port %d. Games saved on port %d remain there.", port, actual, port)
			}
			var e error
			if e = os.MkdirAll(data, 0700); e == nil {
				e = os.WriteFile(portFile, []byte(strconv.Itoa(actual)), 0600)
			}
			if e != nil {
				log.Println("Could not remember library port:", e)
			}
		}
	}
	workspace := &workspace{status: cfg}
	workspace.start(false)
	server := http.Server{Handler: workspace.handler(), ReadTimeout: 10 * time.Second, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	url := "http://" + ln.Addr().String()
	log.Println("Quiet Move is running at", url, "(Ctrl+C to quit)")
	if standalone && open && trayAvailable {
		return desktop(&server, ln, workspace, url)
	}
	if open {
		go func() {
			if err := openURL(url); err != nil {
				log.Println("Open the URL above in your browser.", err)
			}
		}()
	}
	return server.Serve(ln)
}

// Keep the same browser origin for saved games. Never open an unrelated server.
func listenLocal(port int, auto bool) (net.Listener, string, error) {
	var err error
	for i := 0; i < 10; i++ {
		candidate := port + i
		if port >= 8080 && port <= 8089 && candidate > 8089 {
			candidate -= 10
		}
		addr := fmt.Sprintf("127.0.0.1:%d", candidate)
		var ln net.Listener
		ln, err = net.Listen("tcp4", addr)
		if err == nil {
			return ln, "", nil
		}
		if !auto {
			break
		}
		url := "http://" + addr
		if isQuietMove(url) {
			return nil, url, nil
		}
	}
	return nil, "", err
}

// Check the page title and icon URL shared by older builds, not the artwork.
func isQuietMove(url string) bool {
	client := http.Client{Timeout: time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Get(url + "/")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, 1024))
	return err == nil && bytes.Contains(b, []byte("<title>Quiet Move · Game analysis</title>")) &&
		bytes.Contains(b, []byte(`href="/quiet-move.svg"`))
}

func runningVersion(url string) string {
	c := http.Client{Timeout: time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	if r, e := c.Get(url + "/status"); e == nil {
		defer r.Body.Close()
		var info engineStatus
		if json.NewDecoder(io.LimitReader(r.Body, 4096)).Decode(&info) == nil && info.App == "Quiet Move" && info.Version != "" {
			return info.Version
		}
	}
	return "(older or development build)"
}

func openURL(url string) error {
	switch runtime.GOOS {
	case "darwin":
		return exec.Command("open", url).Run()
	case "windows":
		return exec.Command("rundll32.exe", "url.dll,FileProtocolHandler", url).Run()
	default:
		return exec.Command("xdg-open", url).Run()
	}
}
