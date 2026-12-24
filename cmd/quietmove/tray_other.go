//go:build !windows && !darwin

package main

// Linux launch errors are reported on stderr.
func showError(string) {}
