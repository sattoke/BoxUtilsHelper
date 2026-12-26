package main

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestCacheManagement(t *testing.T) {
	home := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", home)
	t.Setenv("LocalAppData", home)
	base := filepath.Join(home, "BoxUtilsHelper", "cache")
	put := func(rel string) string {
		path := filepath.Join(base, rel)
		if os.MkdirAll(filepath.Dir(path), 0700) != nil || os.WriteFile(path, []byte("abc"), 0600) != nil {
			t.Fatal(rel)
		}
		return path
	}
	old := put("app.box.com/files/12/version-345/a.txt")
	newFile := put("comparisons/diff-123/left/content.txt")
	unrelated := put("comparisons/diff-123/right/private.txt")
	link := filepath.Join(base, "comparisons/diff-123/right/content.txt")
	os.Symlink(unrelated, link)
	past := time.Now().Add(-8 * 24 * time.Hour)
	if os.Chtimes(old, past, past) != nil {
		t.Fatal("timestamp")
	}
	if r := cacheRequest("expire", 1); r["original"] != (usage{1, 3}) || r["converted"] != (usage{1, 3}) {
		t.Fatal(r)
	}
	if r := cacheRequest("expire", 7); r["removed"] != 1 {
		t.Fatal(r)
	}
	if _, e := os.Stat(old); !os.IsNotExist(e) {
		t.Fatal("expired")
	}
	if _, e := os.Stat(newFile); e != nil {
		t.Fatal(e)
	}
	if r := cacheRequest("cacheClear", 0); r["removed"] != 1 {
		t.Fatal(r)
	}
	if _, e := os.Stat(unrelated); e != nil {
		t.Fatal(e)
	}
}
func TestChecks(t *testing.T) {
	if checkEnvironment("testTool", "unknown")["passed"] != false {
		t.Fatal("unexpected launch")
	}
	r := checkEnvironment("testPreprocess", "")
	if r["passed"] != true {
		t.Fatal(r)
	}
	if _, e := os.Stat(officeExecutable()); e == nil && r["images"] != true {
		t.Fatal(r)
	}
}

func TestCacheRejectsLinkedRoot(t *testing.T) {
	home, other := t.TempDir(), t.TempDir()
	t.Setenv("XDG_CACHE_HOME", home)
	t.Setenv("LocalAppData", home)
	if e := os.Symlink(other, filepath.Join(home, "BoxUtilsHelper")); e != nil {
		t.Skip(e)
	}
	if cacheRequest("cacheClear", 0)["status"] != "error" {
		t.Fatal("linked root accepted")
	}
}
