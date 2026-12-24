//go:build !windows && (!darwin || !cgo)

package main

import (
	"net"
	"net/http"
)

const trayAvailable = false

func showError(string)                                             {}
func desktop(*http.Server, net.Listener, *workspace, string) error { panic("desktop unavailable") }
