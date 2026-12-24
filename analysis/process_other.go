//go:build !windows

package analysis

import "os/exec"

func hideEngineWindow(*exec.Cmd) {}
