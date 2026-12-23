package main

import (
	"bytes"
	"chessgif/analysis"
	"chessgif/internal/stockfish"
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
		if standalone && *open && runtime.GOOS == "windows" {
			fmt.Println("Press Enter to close Quiet Move.")
			fmt.Scanln()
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
	ln, existing, err := listenLocal(port, auto)
	if err != nil {
		return fmt.Errorf("cannot start Quiet Move on port %d. Close the other instance or try another -port. %w", port, err)
	}
	if existing != "" {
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
		if install {
			if info, err := os.Stat(enginePath); err != nil || info.Size() == 0 {
				if err := stockfish.Install(enginePath); err != nil {
					log.Printf("Engine setup failed: %v", err)
				}
			}
		}
	}
	engine, err := analysis.New(enginePath, filepath.Join(data, "cache"), analysis.Balanced())
	if err != nil {
		log.Printf("Analysis unavailable: %v. GIF export still works.", err)
	}
	server := http.Server{Handler: handler(engine), ReadTimeout: 10 * time.Second, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	url := "http://" + ln.Addr().String()
	log.Println("Quiet Move is running at", url, "(Ctrl+C to quit)")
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
		addr := fmt.Sprintf("127.0.0.1:%d", port+i)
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

// The bundled logo also identifies older versions without a status endpoint.
func isQuietMove(url string) bool {
	client := http.Client{Timeout: time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Get(url + "/quiet-move.svg")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, int64(len(logo)*2)))
	normalize := func(svg []byte) []byte { return bytes.TrimSpace(bytes.ReplaceAll(svg, []byte("\r\n"), []byte("\n"))) }
	return err == nil && bytes.Equal(normalize(b), normalize(logo))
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
