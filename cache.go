package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// Only visit known Helper output layouts. Never accept a path from the client.
var originalPath = regexp.MustCompile(`^([a-zA-Z0-9-]+\.)*app\.box\.com/files/[0-9]+/(version-|V)[0-9]+/[^/]+$`)
var convertedPath = regexp.MustCompile(`^comparisons/diff-[0-9]+/(BoxUtils-Excel\.html|(left|right)/(content\.txt|page-[0-9]+\.png|[0-9]{3,}_[^/]*\.tsv))$`)

type usage struct {
	Files int
	Bytes int64
}

func cacheRequest(action string, days float64) map[string]any {
	fail := map[string]any{"status": "error"}
	base, err := os.UserCacheDir()
	if err != nil || !filepath.IsAbs(base) {
		return fail
	}
	for _, part := range []string{"BoxUtilsHelper", "cache"} {
		base = filepath.Join(base, part)
		if action == "cacheOpen" {
			if err := os.Mkdir(base, 0700); err != nil && !os.IsExist(err) {
				return fail
			}
		}
		info, e := os.Lstat(base)
		if !os.IsNotExist(e) && (e != nil || !info.IsDir() || unsafeEntry(info)) {
			return fail
		}
	}
	if action == "cacheOpen" {
		if exec.Command("explorer.exe", base).Start() != nil {
			return fail
		}
		return map[string]any{"status": "success"}
	}
	var original, converted usage
	skipped, removed := 0, 0
	cutoff := time.Now().Add(-time.Duration(days) * 24 * time.Hour)
	clean := action == "cacheClear" || (action == "expire" && (days == 7 || days == 30 || days == 90))
	dirs := map[string]bool{}
	err = filepath.WalkDir(base, func(path string, d os.DirEntry, e error) error {
		if e != nil {
			if path == base {
				return e
			}
			skipped++
			return nil
		}
		info, e := d.Info()
		if e != nil || unsafeEntry(info) {
			skipped++
			if d.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if !info.Mode().IsRegular() || strings.HasPrefix(d.Name(), ".download-") {
			return nil
		}
		rel, e := filepath.Rel(base, path)
		if e != nil {
			return e
		}
		rel = filepath.ToSlash(rel)
		var bucket *usage
		switch {
		case originalPath.MatchString(rel):
			bucket = &original
		case convertedPath.MatchString(rel):
			bucket = &converted
		default:
			return nil
		}
		if clean && info.ModTime().Before(cutoff) {
			if canRemove(path) && os.Remove(path) == nil {
				removed++
				for dir := filepath.Dir(path); dir != base; dir = filepath.Dir(dir) {
					dirs[dir] = true
				}
				return nil
			}
			skipped++
		}
		bucket.Files++
		bucket.Bytes += info.Size()
		return nil
	})
	if err != nil && !os.IsNotExist(err) {
		return fail
	}
	// Remove only empty directories, deepest first.
	for depth := 5; depth >= 1; depth-- {
		for dir := range dirs {
			rel, _ := filepath.Rel(base, dir)
			if strings.Count(filepath.ToSlash(rel), "/")+1 == depth {
				os.Remove(dir)
			}
		}
	}
	return map[string]any{"status": "success", "original": original, "converted": converted, "skipped": skipped, "removed": removed}
}
