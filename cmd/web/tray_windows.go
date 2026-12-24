package main

import (
	_ "embed"
	"golang.org/x/sys/windows"
)

//go:embed icons/logo.ico
var trayIcon []byte

func showError(message string) {
	windows.MessageBox(0, windows.StringToUTF16Ptr(message), windows.StringToUTF16Ptr("Quiet Move"), windows.MB_ICONERROR)
}
