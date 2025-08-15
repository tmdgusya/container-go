//go:build linux

package main

import "syscall"

func getSysProcAttr() *syscall.SysProcAttr {
	return &syscall.SysProcAttr{
		Cloneflags: syscall.CLONE_NEWUTS,
	}
}

func setHostname(hostname string) error {
	return syscall.Sethostname([]byte(hostname))
}
