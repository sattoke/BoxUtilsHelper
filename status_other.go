//go:build !windows

package main

import "os"

func boxParent() string { return os.Getenv("USERPROFILE") }
