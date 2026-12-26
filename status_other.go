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

func unsafeEntry(info os.FileInfo) bool { return info.Mode()&os.ModeSymlink != 0 }
func canRemove(path string) bool        { return true }
