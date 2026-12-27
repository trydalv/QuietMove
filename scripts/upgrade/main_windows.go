// Command upgrade runs from NSIS's private temporary directory, before any
// installed files are replaced. It never terminates a process forcibly.
package main

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"golang.org/x/sys/windows"
)

const (
	ready    = 0
	declined = 2
	blocked  = 3
	wmClose  = 0x0010
	idYes    = 6
)

var postMessage = windows.NewLazySystemDLL("user32.dll").NewProc("PostMessageW")

func main() {
	if len(os.Args) != 3 {
		os.Exit(blocked)
	}
	owner, err := strconv.ParseUint(os.Args[2], 0, 64)
	if err != nil {
		os.Exit(blocked)
	}
	os.Exit(prepare(os.Args[1], func() bool {
		// No owner means a silent installation. Never close an app unattended.
		if owner == 0 {
			return false
		}
		answer, err := windows.MessageBox(windows.HWND(owner),
			windows.StringToUTF16Ptr("Quiet Move is running. Close it and continue installing?\n\nSave any work first. Analysis in progress will stop. Your saved library will stay on this computer.\n\nChoose No to leave Quiet Move open and cancel setup."),
			windows.StringToUTF16Ptr("Quiet Move Setup"), windows.MB_YESNO|windows.MB_DEFBUTTON2|windows.MB_ICONWARNING|windows.MB_SETFOREGROUND)
		return err == nil && answer == idYes
	}))
}

type instance struct {
	hwnd    windows.HWND
	pid     uint32
	process windows.Handle
}

func prepare(target string, confirm func() bool) int {
	if !filepath.IsAbs(target) || !strings.EqualFold(filepath.Base(target), "QuietMove.exe") {
		return blocked
	}
	target = filepath.Clean(target)
	if _, err := os.Stat(target); os.IsNotExist(err) {
		return ready
	} else if err != nil {
		return blocked
	}

	// EnumWindows includes the hidden window used by tray-only releases.
	// Match both the window class and full executable path. Other Wails apps
	// and portable copies of Quiet Move must be left alone.
	var running []instance
	defer func() {
		for _, p := range running {
			windows.CloseHandle(p.process)
		}
	}()
	visit := windows.NewCallback(func(hwnd windows.HWND, _ uintptr) uintptr {
		var class [128]uint16
		if _, err := windows.GetClassName(hwnd, &class[0], int32(len(class))); err != nil {
			return 1
		}
		switch windows.UTF16ToString(class[:]) {
		case "WailsWebviewWindow", "SystrayClass":
		default:
			return 1
		}
		var pid uint32
		if _, err := windows.GetWindowThreadProcessId(hwnd, &pid); err != nil {
			return 1
		}
		for _, p := range running {
			if p.pid == pid {
				return 1
			}
		}
		proc, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION|windows.SYNCHRONIZE, false, pid)
		if err != nil {
			return 1
		}
		size := uint32(32768)
		path := make([]uint16, size)
		if windows.QueryFullProcessImageName(proc, 0, &path[0], &size) == nil && strings.EqualFold(windows.UTF16ToString(path[:size]), target) {
			running = append(running, instance{hwnd, pid, proc})
		} else {
			windows.CloseHandle(proc)
		}
		return 1
	})
	if windows.EnumWindows(visit, nil) != nil {
		return blocked
	}
	if len(running) > 0 && !confirm() {
		return declined
	}
	for _, p := range running {
		if state, _ := windows.WaitForSingleObject(p.process, 0); state == windows.WAIT_OBJECT_0 {
			continue
		}
		// The user may have closed the original window while deciding.
		var pid uint32
		if _, err := windows.GetWindowThreadProcessId(p.hwnd, &pid); err != nil || pid != p.pid {
			return blocked
		}
		if ok, _, _ := postMessage.Call(uintptr(p.hwnd), wmClose, 0, 0); ok == 0 {
			return blocked
		}
		if state, err := windows.WaitForSingleObject(p.process, 12000); err != nil || state != windows.WAIT_OBJECT_0 {
			return blocked
		}
	}
	// A different lock or a copy still starting up must not lead to a partial upgrade.
	name, err := windows.UTF16PtrFromString(target)
	if err != nil {
		return blocked
	}
	f, err := windows.CreateFile(name, windows.GENERIC_WRITE, windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return blocked
	}
	windows.CloseHandle(f)
	return ready
}
