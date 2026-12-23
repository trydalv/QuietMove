package main

import (
	"chessgif/analysis"
	"chessgif/internal/stockfish"
	"flag"
	"fmt"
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
	if *data == "" && standalone {
		root, err := os.UserCacheDir()
		if err != nil {
			log.Fatal(err)
		}
		*data = filepath.Join(root, "QuietMove")
	}
	ln, err := net.Listen("tcp4", fmt.Sprintf("127.0.0.1:%d", *port))
	if err != nil {
		log.Fatalf("Cannot start Quiet Move on port %d. Close the other instance or try -port 8081. %v", *port, err)
	}
	defer ln.Close()
	log.Println("Quiet Move", version)
	enginePath := *path
	if enginePath == "" {
		enginePath = filepath.Join(*data, analysis.DefaultEnginePath())
		if runtime.GOOS == "linux" && runtime.GOARCH == "arm64" {
			if p, err := exec.LookPath("stockfish"); err == nil {
				enginePath = p
			} else if _, err := os.Stat("/usr/games/stockfish"); err == nil {
				enginePath = "/usr/games/stockfish"
			}
		}
		if *install {
			if info, err := os.Stat(enginePath); err != nil || info.Size() == 0 {
				if err := stockfish.Install(enginePath); err != nil {
					log.Printf("Engine setup failed: %v", err)
				}
			}
		}
	}
	engine, err := analysis.New(enginePath, filepath.Join(*data, "cache"), analysis.Balanced())
	if err != nil {
		log.Printf("Analysis unavailable: %v. GIF export still works.", err)
	}
	server := http.Server{Handler: handler(engine), ReadTimeout: 10 * time.Second, ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	url := "http://" + ln.Addr().String()
	log.Println("Quiet Move is running at", url, "(Ctrl+C to quit)")
	if *open {
		go func() {
			if err := openURL(url); err != nil {
				log.Println("Open the URL above in your browser.", err)
			}
		}()
	}
	log.Fatal(server.Serve(ln))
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
