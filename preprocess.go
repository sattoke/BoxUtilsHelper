package main

import (
	"context"
	_ "embed"
	"errors"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

//go:embed render.ps1
var renderScript string

var (
	errNoOffice = errors.New("diffNoOffice")
	errRender   = errors.New("diffRenderFailed")
	errExtract  = errors.New("diffExtractFailed")
)

func officeExecutable() string {
	if runtime.GOOS != "windows" {
		return "/usr/bin/soffice"
	}
	for _, key := range []string{"ProgramFiles", "ProgramFiles(x86)"} {
		dir := os.Getenv(key)
		if !filepath.IsAbs(dir) {
			continue
		}
		exe := filepath.Join(dir, "LibreOffice", "program", "soffice.com")
		if info, err := os.Stat(exe); err == nil && info.Mode().IsRegular() {
			return exe
		}
	}
	return ""
}

func officeImages(src, dst string) error {
	exe := officeExecutable()
	if exe == "" {
		return errNoOffice
	}
	work, err := os.MkdirTemp("", "BoxUtils-")
	if err != nil {
		return errRender
	}
	defer os.RemoveAll(work)
	// Isolate conversion from existing user sessions and disable document macros.
	profile := filepath.Join(work, "profile")
	if os.MkdirAll(filepath.Join(profile, "user"), 0700) != nil {
		return errRender
	}
	settings := `<oor:items xmlns:oor="http://openoffice.org/2001/registry"><item oor:path="/org.openoffice.Office.Common/Security/Scripting"><prop oor:name="MacroSecurityLevel" oor:op="fuse"><value>3</value></prop><prop oor:name="DisableMacrosExecution" oor:op="fuse"><value>true</value></prop></item></oor:items>`
	if os.WriteFile(filepath.Join(profile, "user", "registrymodifications.xcu"), []byte(settings), 0600) != nil {
		return errRender
	}
	u := url.URL{Scheme: "file", Path: "/" + strings.TrimPrefix(filepath.ToSlash(profile), "/")}
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
	defer cancel()
	cmd := exec.CommandContext(ctx, exe, "-env:UserInstallation="+u.String(), "--headless", "--norestore", "--convert-to", "pdf", "--outdir", work, src)
	if runHidden(cmd) != nil {
		return errRender
	}
	name := filepath.Base(src)
	pdf := filepath.Join(work, strings.TrimSuffix(name, filepath.Ext(name))+".pdf")
	if info, err := os.Stat(pdf); err != nil || info.Size() == 0 {
		return errRender
	}
	if runtime.GOOS == "windows" {
		shell := filepath.Join(os.Getenv("SystemRoot"), "System32", "WindowsPowerShell", "v1.0", "powershell.exe")
		cmd = exec.CommandContext(ctx, shell, "-NoProfile", "-NonInteractive", "-Command", renderScript)
		cmd.Env = append(os.Environ(), "BU_PDF="+pdf, "BU_PAGES="+dst)
	} else {
		cmd = exec.CommandContext(ctx, "/usr/bin/pdftoppm", "-png", "-scale-to", "1920", pdf, filepath.Join(dst, "page"))
	}
	if runHidden(cmd) != nil {
		return errRender
	}
	entries, err := os.ReadDir(dst)
	if err != nil {
		return errRender
	}
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".png") {
			return nil
		}
	}
	return errRender
}

type comparisonError struct {
	error
	item int
}

// Keep successful outputs for tools that pass paths to an existing process.
func prepareComparison(mode string, files [2]string, versions ...string) ([2]string, string, error) {
	if mode == "" || mode == "none" {
		return files, "", nil
	}
	excel := mode == "sheets" || mode == "sheetFormulas" || mode == "cells"
	if !excel && mode != "text" && mode != "image" && mode != "both" {
		return files, "", errExtract
	}
	for _, file := range files {
		if excel && !strings.EqualFold(filepath.Ext(file), ".xlsx") {
			return files, "", errExtract
		}
		switch strings.ToLower(filepath.Ext(file)) {
		case ".pptx", ".docx", ".xlsx":
		default:
			return files, "", errExtract
		}
	}
	cache, err := os.UserCacheDir()
	if err != nil {
		return files, "", errCache
	}
	root := filepath.Join(cache, "BoxUtilsHelper", "cache", "comparisons")
	if os.MkdirAll(root, 0700) != nil {
		return files, "", errCache
	}
	dir, err := os.MkdirTemp(root, "diff-")
	if err != nil {
		return files, "", errCache
	}
	if excel {
		result, err := compareExcel(mode, files, dir, versions)
		if err != nil {
			os.RemoveAll(dir)
			return files, "", err
		}
		return result, dir, nil
	}
	var result [2]string
	var item int
	for i, src := range files {
		item = i + 1
		dst := filepath.Join(dir, []string{"left", "right"}[i])
		result[i] = dst
		if os.Mkdir(dst, 0700) != nil {
			err = errCache
			break
		}
		info, statErr := os.Stat(src)
		if statErr != nil || !info.Mode().IsRegular() {
			err = errCache
			break
		}
		// A zero-byte version has no XML or pages. Keep an empty text
		// counterpart for WinMerge and never send this side to LibreOffice.
		empty := info.Size() == 0
		if mode != "image" {
			text := filepath.Join(dst, "content.txt")
			if empty {
				if os.WriteFile(text, nil, 0600) != nil {
					err = errCache
				}
			} else {
				err = extractOffice(src, text)
			}
			if err != nil {
				break
			}
			if mode == "text" {
				result[i] = text
			}
		}
		if mode != "text" && !empty {
			if err = officeImages(src, dst); err != nil {
				break
			}
		}
	}
	if err != nil {
		os.RemoveAll(dir)
		return files, "", comparisonError{err, item}
	}
	return result, dir, nil
}
