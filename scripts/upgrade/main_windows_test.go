package main

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"testing"
	"time"
	"unsafe"

	"github.com/wailsapp/wails/v3/pkg/w32"
	"golang.org/x/sys/windows"
)

// The child test process owns a hidden window like either released launcher.
// A clean exit requires receiving and handling the normal close notification.
func TestWindowFixture(t *testing.T) {
	class := os.Getenv("QUIETMOVE_TEST_CLASS")
	if class == "" {
		t.Skip("subprocess only")
	}
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	wc := w32.WNDCLASSEX{Instance: w32.GetModuleHandle(""), ClassName: w32.MustStringToUTF16Ptr(class)}
	wc.Size = uint32(unsafe.Sizeof(wc))
	wc.WndProc = windows.NewCallback(func(hwnd w32.HWND, msg uint32, w, l uintptr) uintptr {
		if msg == w32.WM_DESTROY {
			w32.PostQuitMessage(0)
			return 0
		}
		return w32.DefWindowProc(hwnd, msg, w, l)
	})
	if w32.RegisterClassEx(&wc) == 0 || w32.CreateWindowEx(0, wc.ClassName, nil, 0, 0, 0, 0, 0, 0, 0, wc.Instance, nil) == 0 {
		t.Fatal("create test window")
	}
	fmt.Println("ready")
	var msg w32.MSG
	for w32.GetMessage(&msg, 0, 0, 0) > 0 {
		w32.DispatchMessage(&msg)
	}
}

func TestUpgrade(t *testing.T) {
	self, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	raw, err := os.ReadFile(self)
	if err != nil {
		t.Fatal(err)
	}
	for _, class := range []string{"SystrayClass", "WailsWebviewWindow"} {
		t.Run(class, func(t *testing.T) {
			target := filepath.Join(t.TempDir(), "QuietMove.exe")
			portable := filepath.Join(t.TempDir(), "QuietMove.exe")
			deny := func() bool { t.Fatal("unexpected prompt"); return false }
			if prepare(target, deny) != ready {
				t.Fatal("new install blocked")
			}
			for _, path := range []string{target, portable} {
				if err := os.WriteFile(path, raw, 0700); err != nil {
					t.Fatal(err)
				}
			}
			ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
			defer cancel()
			cmd := exec.CommandContext(ctx, target, "-test.run=^TestWindowFixture$")
			cmd.Env = append(os.Environ(), "QUIETMOVE_TEST_CLASS="+class)
			stdout, err := cmd.StdoutPipe()
			if err != nil {
				t.Fatal(err)
			}
			if err = cmd.Start(); err != nil {
				t.Fatal(err)
			}
			defer func() {
				if cmd.ProcessState == nil {
					cancel()
					cmd.Wait()
				}
			}()
			if line, _ := bufio.NewReader(stdout).ReadString('\n'); line != "ready\n" {
				t.Fatalf("window startup: %q", line)
			}
			if prepare(portable, deny) != ready {
				t.Fatal("unrelated copy blocked")
			}
			if prepare(target, func() bool { return false }) != declined {
				t.Fatal("decline failed")
			}

			// Only CI sets this to a freshly built NSIS installer.
			if setup := os.Getenv("QUIETMOVE_TEST_INSTALLER"); setup != "" {
				install := exec.CommandContext(ctx, setup, "/S", "/D="+filepath.Dir(target))
				var code *exec.ExitError
				if err := install.Run(); !errors.As(err, &code) || code.ExitCode() != 2 {
					t.Fatalf("silent upgrade must decline: %v", err)
				}
				if _, err := os.Stat(filepath.Join(filepath.Dir(target), "NOTICES.txt")); !os.IsNotExist(err) {
					t.Fatal("setup wrote files despite cancellation")
				}
			}
			prompts := 0
			if got := prepare(target, func() bool { prompts++; return true }); got != ready || prompts != 1 {
				t.Fatalf("close: status %d, prompts %d", got, prompts)
			}
			if err := cmd.Wait(); err != nil {
				t.Fatal("did not exit gracefully", err)
			}
			if prepare(target, deny) != ready {
				t.Fatal("clean upgrade blocked")
			}
		})
	}
}
