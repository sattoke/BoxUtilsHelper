//go:build !windows

package main

import (
	"os"
	"os/exec"
)

func boxParent() string { return os.Getenv("USERPROFILE") }

func runHidden(cmd *exec.Cmd) error {
	return cmd.Run()
}
