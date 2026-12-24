package main

import "os/exec"

func showError(message string) {
	exec.Command("/usr/bin/osascript", "-e", `on run argv
display alert "Quiet Move" message (item 1 of argv)
end run`, "--", message).Run()
}
