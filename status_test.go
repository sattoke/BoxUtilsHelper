package main

import (
	"os"
	"path/filepath"
	"testing"
)

func TestStatus(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("USERPROFILE", dir)
	t.Setenv("ProgramFiles", dir)
	t.Setenv("ProgramFiles(x86)", "")
	if root, tool := detectPaths(dir, []string{dir}); root != "" || tool != "" {
		t.Fatal(root, tool)
	}
	root := filepath.Join(dir, "Box")
	tool := filepath.Join(dir, "WinMerge", "WinMergeU.exe")
	if err := os.Mkdir(root, 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Dir(tool), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(tool, nil, 0600); err != nil {
		t.Fatal(err)
	}
	gotRoot, gotTool := detectPaths(dir, []string{dir})
	if gotRoot != root || gotTool != tool {
		t.Fatal(gotRoot, gotTool)
	}
	status := helperStatus()
	if status["version"] == "" || status["status"] != "success" {
		t.Fatal(status)
	}
}
