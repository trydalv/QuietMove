// Command setup installs the generic x86-64 Stockfish 18 build once.
package main

import (
	"archive/tar"
	"archive/zip"
	"crypto/sha256"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

func main() {
	if err := install(); err != nil {
		log.Fatal(err)
	}
}

func install() error {
	if runtime.GOARCH != "amd64" {
		return fmt.Errorf("use cmd/web -engine with your local Stockfish build")
	}
	var asset, hash, ext string
	switch runtime.GOOS {
	case "windows":
		asset = "stockfish-windows-x86-64.zip"
		hash = "40cc975817e7eee270b03f354810d20956df565420d320f6dd37d454dc81a139"
		ext = ".exe"
	case "linux":
		asset = "stockfish-ubuntu-x86-64.tar"
		hash = "5c6f38b02a4da5f3ffe763f27da6c3e743eebefd92b50cb3661623b96696adff"
	default:
		return fmt.Errorf("use cmd/web -engine with your local Stockfish build")
	}
	dest := "engines/stockfish-18" + ext
	if info, err := os.Stat(dest); err == nil && info.Size() > 0 {
		fmt.Println("Already installed:", dest)
		return nil
	}
	if err := os.MkdirAll("engines", 0755); err != nil {
		return err
	}
	file, err := os.CreateTemp("engines", "archive-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	fmt.Println("Downloading", asset)
	client := http.Client{Timeout: 5 * time.Minute}
	resp, err := client.Get("https://github.com/official-stockfish/Stockfish/releases/download/sf_18/" + asset)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return fmt.Errorf("download: %s", resp.Status)
	}
	h := sha256.New()
	size, err := io.Copy(io.MultiWriter(file, h), io.LimitReader(resp.Body, 130<<20))
	if err != nil {
		return err
	}
	if fmt.Sprintf("%x", h.Sum(nil)) != hash {
		return fmt.Errorf("Stockfish archive checksum mismatch")
	}
	name := asset[:len(asset)-4] + ext
	if ext == ".exe" {
		z, err := zip.NewReader(file, size)
		if err != nil {
			return err
		}
		for _, entry := range z.File {
			if filepath.Base(entry.Name) == name {
				src, err := entry.Open()
				if err != nil {
					return err
				}
				defer src.Close()
				return save(src, dest)
			}
		}
	} else {
		if _, err = file.Seek(0, 0); err != nil {
			return err
		}
		t := tar.NewReader(file)
		for {
			entry, err := t.Next()
			if err == io.EOF {
				break
			}
			if err != nil {
				return err
			}
			if filepath.Base(entry.Name) == name && entry.Typeflag == tar.TypeReg {
				return save(t, dest)
			}
		}
	}
	return fmt.Errorf("missing %s in archive", name)
}

func save(src io.Reader, dest string) error {
	out, err := os.CreateTemp("engines", "engine-*")
	if err != nil {
		return err
	}
	defer os.Remove(out.Name())
	_, err = io.Copy(out, src)
	closeErr := out.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	if err = os.Chmod(out.Name(), 0755); err != nil {
		return err
	}
	if err = os.Rename(out.Name(), dest); err != nil {
		return err
	}
	fmt.Println("Installed", dest)
	return nil
}
