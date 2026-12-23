// Package stockfish installs a checksum-pinned official Stockfish release.
package stockfish

import (
	"archive/tar"
	"archive/zip"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"time"
)

type release struct{ asset, hash string }

var builds = map[string]release{
	"windows/amd64": {"stockfish-windows-x86-64.zip", "40cc975817e7eee270b03f354810d20956df565420d320f6dd37d454dc81a139"},
	"windows/arm64": {"stockfish-windows-armv8.zip", "7bc5880c11a58b2fdc4fcd606bf5cb593230026eb501a5a8865dc79fda5ea5fd"},
	"linux/amd64":   {"stockfish-ubuntu-x86-64.tar", "5c6f38b02a4da5f3ffe763f27da6c3e743eebefd92b50cb3661623b96696adff"},
	"darwin/amd64":  {"stockfish-macos-x86-64.tar", "e7d7a2bca13915419d41ac6cb8cedb123dd2ba1c39a22c574df7a2aa3f526592"},
	"darwin/arm64":  {"stockfish-macos-m1-apple-silicon.tar", "4d77c4aa3ad9bd1ea8111f2ac5a4620fe7ebf998d6893bf828d49ccd579c8cb0"},
}

func Install(dest string) error {
	return Setup(context.Background(), dest, false)
}

func Setup(ctx context.Context, dest string, repair bool) error {
	b, ok := builds[runtime.GOOS+"/"+runtime.GOARCH]
	if !ok {
		return fmt.Errorf("no official build for %s/%s. Install Stockfish and use -engine /path/to/stockfish", runtime.GOOS, runtime.GOARCH)
	}
	asset, hash := b.asset, b.hash
	if info, err := os.Stat(dest); !repair && err == nil && info.Size() > 0 {
		fmt.Println("Already installed:", dest)
		return nil
	}
	if err := os.MkdirAll(filepath.Dir(dest), 0755); err != nil {
		return err
	}
	file, err := os.CreateTemp(filepath.Dir(dest), "archive-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	defer file.Close()
	fmt.Println("Downloading", asset)
	client := http.Client{Timeout: 5 * time.Minute}
	req, err := http.NewRequestWithContext(ctx, "GET", "https://github.com/official-stockfish/Stockfish/releases/download/sf_18/"+asset, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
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
	name := asset[:len(asset)-4]
	if filepath.Ext(asset) == ".zip" {
		name += ".exe"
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
	out, err := os.CreateTemp(filepath.Dir(dest), "engine-*")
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
