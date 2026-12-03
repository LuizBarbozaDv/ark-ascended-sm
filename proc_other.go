//go:build !windows

package main

import (
	"os/exec"
	"time"
)

type runningProc struct {
	PID     int
	Exe     string
	Started time.Time
}

func listProcesses(name string) []runningProc { return nil }

func hideWindow(cmd *exec.Cmd) {}

func runningPackaged() bool { return false }

func hideConsoleWindows(pid int) int { return 0 }

func keepConsoleHidden(pid int, done <-chan struct{}) {}
