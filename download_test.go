package main

import (
	"crypto/sha1"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

type downloadTransport func(*http.Request) (*http.Response, error)

func (f downloadTransport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDownloadCache(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("LocalAppData", dir)
	const url = "https://app.box.com/file/123"
	const data = "slide"
	sum := fmt.Sprintf("%x", sha1.Sum([]byte(data)))
	old := http.DefaultClient
	t.Cleanup(func() { http.DefaultClient = old })
	status, body, requests := 403, "error", 0
	http.DefaultClient = &http.Client{Transport: downloadTransport(func(r *http.Request) (*http.Response, error) {
		code := 200
		var result string
		switch r.URL.Path {
		case "/2.0/files/123":
			result = `{"id":"123","name":"test.pptx","file_version":{"id":"44"}}`
		case "/2.0/files/123/versions":
			result = fmt.Sprintf(`{"total_count":1,"entries":[{"id":"33","size":5,"sha1":"%s"}]}`, sum)
		case "/2.0/files/123/content":
			if r.URL.Query().Get("version") != "33" {
				t.Fatal("unexpected version")
			}
			requests++
			code, result = status, body
		default:
			t.Fatal("unexpected endpoint")
		}
		return &http.Response{StatusCode: code, Body: io.NopCloser(strings.NewReader(result))}, nil
	})}
	cache, err := os.UserCacheDir()
	if err != nil {
		t.Fatal(err)
	}
	base := filepath.Join(cache, "BoxUtilsHelper", "cache", "app.box.com", "files", "123")
	legacy := filepath.Join(base, "V1", "test.pptx")
	if err := os.MkdirAll(filepath.Dir(legacy), 0700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(legacy, []byte("old"), 0600); err != nil {
		t.Fatal(err)
	}
	for _, sample := range []struct {
		code int
		body string
	}{{403, "error"}, {202, ""}, {200, "par"}, {200, "wrong"}} {
		status, body = sample.code, sample.body
		if _, err := downloadFile("", url, "V1"); err == nil {
			t.Fatal("bad response accepted")
		}
		files, _ := os.ReadDir(filepath.Join(base, "version-33"))
		if len(files) != 0 {
			t.Fatal("incomplete cache file left behind")
		}
	}
	status, body = 200, data
	load := func() string {
		path, err := downloadFile("", url, "V1")
		if err != nil {
			t.Fatal(err)
		}
		content, err := os.ReadFile(path)
		if err != nil || string(content) != data {
			t.Fatal("wrong content")
		}
		return path
	}
	path := load()
	load()
	if requests != 5 {
		t.Fatal("valid cache not reused")
	}
	if err := os.WriteFile(path, []byte("wrong"), 0600); err != nil {
		t.Fatal(err)
	}
	load()
	if requests != 6 {
		t.Fatal("damaged cache not repaired")
	}
	if b, err := os.ReadFile(legacy); err != nil || string(b) != "old" {
		t.Fatal("legacy file modified")
	}
	if _, err := downloadFile("", url, "V3"); err == nil {
		t.Fatal("unknown version accepted")
	}
}

func TestCurrentVersion(t *testing.T) {
	v, err := resolveVersion(map[string]any{"size": float64(0), "file_version": map[string]any{"id": "99"}}, map[string]any{"total_count": float64(0)}, "V1")
	if err != nil || v.id != "99" || v.size != 0 {
		t.Fatal(v, err)
	}
}
