//go:build darwin

package main

import (
	"fmt"
	"syscall"
)

func getSysProcAttr() *syscall.SysProcAttr {
	// Container features not available on macOS
	return &syscall.SysProcAttr{}
}

func setHostname(hostname string) error {
	// Hostname setting not supported on macOS for containers
	fmt.Printf("Note: hostname setting not supported on macOS\n")
	return nil
}
