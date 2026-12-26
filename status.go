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
	tools := installed(programDirs, diffPrograms)
	if len(tools) > 0 {
		return root, tools[0]
	}
	return root, ""
}

var diffPrograms = []string{"WinMerge/WinMergeU.exe", "Beyond Compare 5/BCompare.exe", "Beyond Compare 4/BCompare.exe", "KDiff3/kdiff3.exe"}

func installed(programDirs, programs []string) []string {
	paths := []string{}
	for _, tool := range programs {
		for _, dir := range programDirs {
			if !filepath.IsAbs(dir) {
				continue
			}
			path := filepath.Join(dir, filepath.FromSlash(tool))
			if info, err := os.Stat(path); err == nil && info.Mode().IsRegular() {
				paths = append(paths, path)
				break
			}
		}
	}
	return paths
}

func helperStatus() map[string]any {
	dirs := []string{os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)")}
	root, diff := detectPaths(boxParent(), dirs)
	office := func(name string) bool {
		return len(installed(dirs, []string{"Microsoft Office/root/Office16/" + name, "Microsoft Office/Office16/" + name})) > 0
	}
	return map[string]any{
		"status": "success", "version": strings.TrimSpace(version),
		"tools": installed(dirs, diffPrograms), "excel": office("EXCEL.EXE"), "powerpoint": office("POWERPNT.EXE"), "libre": officeExecutable() != "",
		"boxDriveRoot": root, "diffTool": diff,
		"capabilities": []string{"openFolder", "openFile", "showDiff", "officeDiff", "excelDiff", "sheetGrid", "cacheManagement", "environmentTests"},
	}
}
