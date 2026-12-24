package main

import "golang.org/x/sys/windows"

func showError(message string) {
	windows.MessageBox(0, windows.StringToUTF16Ptr(message), windows.StringToUTF16Ptr("Quiet Move"), windows.MB_ICONERROR)
}
