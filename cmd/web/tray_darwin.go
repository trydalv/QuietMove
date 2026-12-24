//go:build cgo

package main

import (
	_ "embed"
	"os/exec"
)

//go:embed icons/logo.png
var trayIcon []byte

func showError(message string) {
	exec.Command("/usr/bin/osascript", "-e", `on run argv
display alert "Quiet Move" message (item 1 of argv)
end run`, "--", message).Run()
}
