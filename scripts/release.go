//go:build ignore

// Run from the project root with go run scripts/release.go v0.1.0-beta.1.
package main

import (
	"archive/tar"
	"archive/zip"
	"compress/gzip"
	"crypto/sha256"
	"fmt"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
func read(path string) []byte { b, err := os.ReadFile(path); check(err); return b }

func notices() []byte {
	var text strings.Builder
	text.WriteString("Quiet Move uses the FreeType-Go software under the FreeType License.\n")
	text.WriteString("Stockfish 18 is downloaded separately. Source and GPL license: https://github.com/official-stockfish/Stockfish/tree/sf_18\n")
	add := func(name, path string) { fmt.Fprintf(&text, "\n--- %s ---\n%s\n", name, read(path)) }
	add("Go", filepath.Join(runtime.GOROOT(), "LICENSE"))
	add("DejaVu", "assets/LICENSE-DejaVu")
	output, err := exec.Command("go", "list", "-deps", "-f", "{{with .Module}}{{if not .Main}}{{.Path}}|{{.Dir}}{{end}}{{end}}", "./cmd/web").Output()
	check(err)
	seen := map[string]bool{}
	for _, line := range strings.Split(string(output), "\n") {
		name, dir, ok := strings.Cut(strings.TrimSpace(line), "|")
		if !ok || seen[name] {
			continue
		}
		seen[name] = true
		file := "LICENSE"
		if name == "github.com/fogleman/gg" {
			file = "LICENSE.md"
		}
		if name == "github.com/golang/freetype" {
			file = "licenses/ftl.txt"
		}
		add(name, filepath.Join(dir, file))
	}
	return []byte(text.String())
}

type entry struct {
	name string
	data []byte
	mode int64
}

func pack(windows bool, path string, files []entry) {
	out, err := os.Create(path)
	check(err)
	if windows {
		z := zip.NewWriter(out)
		for _, f := range files {
			w, err := z.Create(f.name)
			check(err)
			_, err = w.Write(f.data)
			check(err)
		}
		check(z.Close())
	} else {
		g := gzip.NewWriter(out)
		t := tar.NewWriter(g)
		for _, f := range files {
			check(t.WriteHeader(&tar.Header{Name: f.name, Size: int64(len(f.data)), Mode: f.mode}))
			_, err = t.Write(f.data)
			check(err)
		}
		check(t.Close())
		check(g.Close())
	}
	check(out.Close())
}

func main() {
	if len(os.Args) != 2 || !regexp.MustCompile(`^v[0-9]+\.[0-9]+\.[0-9]+(-[a-z]+\.[0-9]+)?$`).MatchString(os.Args[1]) {
		log.Fatal("expected a version such as v0.1.0-beta.1")
	}
	version := os.Args[1]
	dir := filepath.Join("dist", version)
	check(os.MkdirAll(dir, 0755))
	tmp, err := os.MkdirTemp("", "quietmove-build-")
	check(err)
	defer os.RemoveAll(tmp)
	credits := notices()
	var sums strings.Builder
	for _, platform := range []string{"windows", "darwin", "linux"} {
		for _, arch := range []string{"amd64", "arm64"} {
			binary, ext := "QuietMove", ".tar.gz"
			if platform == "windows" {
				binary, ext = "QuietMove.exe", ".zip"
			}
			hardware := map[string]string{
				"darwin/arm64":  "Mac-Apple-Silicon-M-Series",
				"darwin/amd64":  "Mac-Intel",
				"windows/amd64": "Windows-Intel-AMD-x64",
				"windows/arm64": "Windows-ARM64-Snapdragon",
				"linux/amd64":   "Linux-Intel-AMD-x64",
				"linux/arm64":   "Linux-ARM64",
			}
			name := "QuietMove-" + hardware[platform+"/"+arch] + "-" + version + ext
			fmt.Println(name)
			exe := filepath.Join(tmp, binary)
			cmd := exec.Command("go", "build", "-trimpath", "-buildvcs=false", "-ldflags", "-s -w -X main.version="+version, "-o", exe, "./cmd/web")
			cmd.Env = append(os.Environ(), "CGO_ENABLED=0", "GOOS="+platform, "GOARCH="+arch)
			cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
			check(cmd.Run())
			path := filepath.Join(dir, name)
			pack(platform == "windows", path, []entry{{binary, read(exe), 0755}, {"START-HERE.txt", read("scripts/START-HERE.txt"), 0644}, {"NOTICES.txt", credits, 0644}})
			fmt.Fprintf(&sums, "%x  %s\n", sha256.Sum256(read(path)), name)
		}
	}
	check(os.WriteFile(filepath.Join(dir, "SHA256SUMS.txt"), []byte(sums.String()), 0644))
}
