package main

import (
	_ "embed"
	"os"
	"path/filepath"
	"strings"
)

//go:embed VERSION
var version string

// Only fixed locations are probed. No path or executable is accepted from the browser.
func detectPaths(parent string, programDirs []string) (string, string) {
	root := ""
	if filepath.IsAbs(parent) {
		candidate := filepath.Join(parent, "Box")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			root = candidate
		}
	}
	for _, tool := range []string{"WinMerge/WinMergeU.exe", "Beyond Compare 5/BCompare.exe", "Beyond Compare 4/BCompare.exe", "KDiff3/kdiff3.exe"} {
		for _, dir := range programDirs {
			if !filepath.IsAbs(dir) {
				continue
			}
			path := filepath.Join(dir, filepath.FromSlash(tool))
			if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
				return root, path
			}
		}
	}
	return root, ""
}

func helperStatus() map[string]any {
	root, diff := detectPaths(boxParent(), []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")})
	return map[string]any{
		"status": "success", "version": strings.TrimSpace(version),
		"boxDriveRoot": root, "diffTool": diff,
		"capabilities": []string{"openFolder", "openFile", "showDiff", "officeDiff", "excelDiff", "sheetGrid"},
	}
}
