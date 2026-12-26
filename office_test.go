package main

import (
	"archive/zip"
	"image/png"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func document(t *testing.T, ext string, parts map[string]string) string {
	t.Helper()
	file := filepath.Join(t.TempDir(), "日本語 sample."+ext)
	f, err := os.Create(file)
	if err != nil {
		t.Fatal(err)
	}
	z := zip.NewWriter(f)
	for name, value := range parts {
		w, err := z.Create(name)
		if err != nil {
			t.Fatal(err)
		}
		if _, err = w.Write([]byte(value)); err != nil {
			t.Fatal(err)
		}
	}
	if z.Close() != nil || f.Close() != nil {
		t.Fatal("zip close")
	}
	return file
}
func TestOfficeText(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("LocalAppData", dir)
	word := document(t, "docx", map[string]string{"word/document.xml": `<document><p><t>Hello</t><tab/><t>文書</t></p></document>`})
	slides := document(t, "PPTX", map[string]string{
		"ppt/presentation.xml":             `<presentation xmlns:r="r"><sldIdLst><sldId id="200" r:id="a"/><sldId r:id="b"/></sldIdLst></presentation>`,
		"ppt/_rels/presentation.xml.rels":  `<Relationships><Relationship Id="b" Target="slides/slide1.xml"/><Relationship Id="a" Target="slides/slide2.xml"/></Relationships>`,
		"ppt/slides/slide1.xml":            `<p><t>Last</t></p>`,
		"ppt/slides/slide2.xml":            `<p><t>First</t></p>`,
		"ppt/slides/_rels/slide2.xml.rels": `<Relationships><Relationship Id="n" Target="../notesSlides/n.xml"/></Relationships>`,
		"ppt/notesSlides/n.xml":            `<p><t>メモ</t></p>`,
	})
	sheet := document(t, "xlsx", map[string]string{
		"xl/workbook.xml":            `<workbook xmlns:r="r"><sheets><sheet name="表" r:id="a"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships><Relationship Id="a" Target="/xl/worksheets/s.xml"/></Relationships>`,
		"xl/sharedStrings.xml":       `<sst><si><r><t>One</t></r><r><t>Two</t></r></si></sst>`,
		"xl/worksheets/s.xml":        `<worksheet><c r="A1" t="s"><v>0</v></c><c r="B1"><f>1+2</f><v>3</v></c><c r="C1" t="inlineStr"><is><t>Text</t></is></c></worksheet>`,
	})
	for file, expected := range map[string]string{word: "Hello\t文書\n", slides: "[Slide 1]\nFirst\n[Notes]\nメモ\n[Slide 2]\nLast\n", sheet: "[Sheet: 表]\nA1\tOneTwo\nB1\t3\t=1+2\nC1\tText\n"} {
		paths, _, err := prepareComparison("text", [2]string{file, file})
		if err != nil {
			t.Fatal(err)
		}
		for _, path := range paths {
			b, err := os.ReadFile(path)
			if err != nil || string(b) != expected {
				t.Fatalf("%v %q", err, b)
			}
		}
	}
	broken := document(t, "xlsx", map[string]string{"bad": "bad"})
	if _, _, err := prepareComparison("text", [2]string{word, broken}); err == nil {
		t.Fatal("bad document accepted")
	}
	if paths, _, err := prepareComparison("none", [2]string{word, broken}); err != nil || paths[1] != broken {
		t.Fatal("legacy comparison changed")
	}
}

func TestOfficeLive(t *testing.T) {
	base := os.Getenv("BOXUTILS_OFFICE_FIXTURES")
	if base == "" {
		t.Skip("optional LibreOffice fixture test")
	}
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("LocalAppData", dir)
	for _, ext := range []string{"docx", "xlsx", "pptx"} {
		file := filepath.Join(base, "sample."+ext)
		paths, _, err := prepareComparison("both", [2]string{file, file})
		if err != nil {
			t.Fatal(ext, err)
		}
		for _, folder := range paths {
			data, err := os.ReadFile(filepath.Join(folder, "content.txt"))
			if err != nil || !strings.Contains(string(data), "Hello") {
				t.Fatalf("%s text %s %v", ext, data, err)
			}
			pages, _ := filepath.Glob(filepath.Join(folder, "*.png"))
			want := 1
			if ext == "pptx" {
				want = 2
			}
			if len(pages) != want {
				t.Fatalf("%s: %d pages", ext, len(pages))
			}
			for _, page := range pages {
				f, err := os.Open(page)
				if err != nil {
					t.Fatal(err)
				}
				_, err = png.DecodeConfig(f)
				f.Close()
				if err != nil {
					t.Fatal(err)
				}
			}
		}
	}
}

func TestPresentationSections(t *testing.T) {
	file := document(t, "pptx", map[string]string{
		"ppt/presentation.xml":            `<p:presentation xmlns:p="urn:p" xmlns:p14="urn:sections" xmlns:r="urn:r"><p:sldIdLst><p:sldId id="256" r:id="rId2"/></p:sldIdLst><p:extLst><p14:section><p14:sldIdLst><p14:sldId id="256"/></p14:sldIdLst></p14:section></p:extLst></p:presentation>`,
		"ppt/_rels/presentation.xml.rels": `<Relationships><Relationship Id="rId2" Target="slides/slide1.xml"/></Relationships>`,
		"ppt/slides/slide1.xml":           `<p><t>Title</t></p>`,
	})
	dst := filepath.Join(t.TempDir(), "result.txt")
	if err := extractOffice(file, dst); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(dst); err != nil || string(got) != "[Slide 1]\nTitle\n" {
		t.Fatal("incorrect slide order")
	}
}

func TestBlankPresentation(t *testing.T) {
	file := document(t, "pptx", map[string]string{
		"ppt/presentation.xml":            `<presentation xmlns:r="r"><sldIdLst><sldId id="256" r:id="a"/></sldIdLst></presentation>`,
		"ppt/_rels/presentation.xml.rels": `<Relationships><Relationship Id="a" Target="slides/slide1.xml"/></Relationships>`,
		"ppt/slides/slide1.xml":           `<sld><cSld><spTree/></cSld></sld>`,
	})
	files := []string{file}
	if real := os.Getenv("BOXUTILS_BLANK_PPTX"); real != "" {
		files = append(files, real)
	}
	for _, src := range files {
		dst := filepath.Join(t.TempDir(), "result.txt")
		if err := extractOffice(src, dst); err != nil {
			t.Fatal(err)
		}
		data, err := os.ReadFile(dst)
		if err != nil || !strings.HasPrefix(string(data), "[Slide 1]\n") || strings.Contains(string(data), "[Slide 2]") {
			t.Fatal("expected one blank slide")
		}
	}
}

func TestEmptyAndBrokenPresentations(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("LocalAppData", dir)
	empty := document(t, "pptx", map[string]string{"ppt/presentation.xml": "<presentation/>", "ppt/_rels/presentation.xml.rels": "<Relationships/>"})
	dst := filepath.Join(dir, "result.txt")
	if err := extractOffice(empty, dst); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(dst); string(b) != "[0 slides]\n" {
		t.Fatal("empty presentation")
	}
	broken := filepath.Join(dir, "broken.pptx")
	if err := os.WriteFile(broken, []byte("not an Office file"), 0600); err != nil {
		t.Fatal(err)
	}
	_, _, err := prepareComparison("text", [2]string{empty, broken})
	if err != (comparisonError{errNotZip, 2}) {
		t.Fatalf("wrong reason or side: %v", err)
	}
}

func TestZeroByteComparison(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("LocalAppData", dir)
	for _, ext := range []string{"pptx", "docx", "xlsx"} {
		zero := filepath.Join(dir, "empty."+ext)
		if err := os.WriteFile(zero, nil, 0600); err != nil {
			t.Fatal(err)
		}
		for _, mode := range []string{"text", "image", "both"} {
			paths, _, err := prepareComparison(mode, [2]string{zero, zero})
			if err != nil {
				t.Fatal(ext, mode, err)
			}
			if paths[0] == paths[1] {
				t.Fatal("expected distinct outputs")
			}
			for _, path := range paths {
				if mode != "text" {
					entries, err := os.ReadDir(path)
					if err != nil {
						t.Fatal(err)
					}
					if mode == "image" {
						if len(entries) != 0 {
							t.Fatal("unexpected page")
						}
						continue
					}
					if len(entries) != 1 {
						t.Fatal("expected only content.txt")
					}
					path = filepath.Join(path, "content.txt")
				}
				if b, err := os.ReadFile(path); err != nil || len(b) != 0 {
					t.Fatal("expected empty text")
				}
			}
		}
	}
	zero := filepath.Join(dir, "empty.docx")
	full := document(t, "docx", map[string]string{"word/document.xml": "<document><p><t>Added</t></p></document>"})
	for _, pair := range [][2]string{{zero, full}, {full, zero}} {
		paths, _, err := prepareComparison("text", pair)
		if err != nil {
			t.Fatal(err)
		}
		for i, path := range paths {
			want := ""
			if pair[i] == full {
				want = "Added\n"
			}
			if b, err := os.ReadFile(path); err != nil || string(b) != want {
				t.Fatal("wrong comparison side")
			}
		}
	}
	if _, _, err := prepareComparison("text", [2]string{zero, filepath.Join(dir, "missing.docx")}); err != (comparisonError{errCache, 2}) {
		t.Fatal("missing input treated as empty")
	}
}

func TestZeroByteSlideLive(t *testing.T) {
	base := os.Getenv("BOXUTILS_OFFICE_FIXTURES")
	if base == "" {
		t.Skip("optional LibreOffice fixture test")
	}
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("LocalAppData", dir)
	zero := filepath.Join(dir, "zero.pptx")
	if err := os.WriteFile(zero, nil, 0600); err != nil {
		t.Fatal(err)
	}
	for _, mode := range []string{"text", "image", "both"} {
		paths, _, err := prepareComparison(mode, [2]string{zero, filepath.Join(base, "sample.pptx")})
		if err != nil {
			t.Fatal(err)
		}
		for i, path := range paths {
			if mode != "text" {
				pages, _ := filepath.Glob(filepath.Join(path, "*.png"))
				if len(pages) != i*2 {
					t.Fatal("wrong page count")
				}
				path = filepath.Join(path, "content.txt")
			}
			if mode != "image" {
				b, err := os.ReadFile(path)
				if err != nil || (i == 0 && len(b) != 0) || (i == 1 && !strings.Contains(string(b), "Hello")) {
					t.Fatal("wrong slide content")
				}
			}
		}
	}
}
