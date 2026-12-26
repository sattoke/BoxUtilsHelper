package main

import (
	"archive/zip"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

func checkEnvironment(method, value string) map[string]any {
	result := map[string]any{"status": "success", "passed": false}
	switch method {
	case "checkCommand":
		args := splitString(value)
		if len(args) > 0 && filepath.IsAbs(args[0]) && !strings.HasPrefix(args[0], `\`) && !strings.HasPrefix(args[0], "/") && strings.EqualFold(filepath.Ext(args[0]), ".exe") {
			info, e := os.Stat(args[0])
			result["passed"] = e == nil && info.Mode().IsRegular()
		}
	case "testTool":
		// Never run a user-entered command as a diagnostic.
		for _, path := range helperStatus()["tools"].([]string) {
			if value == path {
				result["passed"] = exec.Command(path).Start() == nil
				break
			}
		}
	case "testPreprocess":
		dir, e := os.MkdirTemp("", "boxutils-check-")
		if e != nil {
			return result
		}
		defer os.RemoveAll(dir)
		file := filepath.Join(dir, "sample.docx")
		if !sampleDocument(file) {
			return result
		}
		out := filepath.Join(dir, "text.txt")
		if extractOffice(file, out) == nil {
			data, _ := os.ReadFile(out)
			result["passed"] = strings.Contains(string(data), "BoxUtils")
		}
		if officeExecutable() != "" {
			result["images"] = officeImages(file, dir) == nil
		}
	}
	return result
}

func sampleDocument(path string) bool {
	f, e := os.Create(path)
	if e != nil {
		return false
	}
	defer f.Close()
	z := zip.NewWriter(f)
	for name, body := range map[string]string{
		"[Content_Types].xml": `<Types xmlns="http://schemas.openxmlformats.org/package/2006/content-types"><Default Extension="rels" ContentType="application/vnd.openxmlformats-package.relationships+xml"/><Override PartName="/word/document.xml" ContentType="application/vnd.openxmlformats-officedocument.wordprocessingml.document.main+xml"/></Types>`,
		"_rels/.rels":         `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships"><Relationship Id="rId1" Target="word/document.xml" Type="http://schemas.openxmlformats.org/officeDocument/2006/relationships/officeDocument"/></Relationships>`,
		"word/document.xml":   `<w:document xmlns:w="http://schemas.openxmlformats.org/wordprocessingml/2006/main"><w:body><w:p><w:r><w:t>BoxUtils</w:t></w:r></w:p></w:body></w:document>`,
	} {
		w, e := z.Create(name)
		if e != nil {
			return false
		}
		if _, e = w.Write([]byte(body)); e != nil {
			return false
		}
	}
	return z.Close() == nil
}
