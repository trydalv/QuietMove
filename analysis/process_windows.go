package analysis

import (
	"golang.org/x/sys/windows"
	"os/exec"
	"syscall"
)

func hideEngineWindow(cmd *exec.Cmd) {
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: windows.CREATE_NO_WINDOW}
}
