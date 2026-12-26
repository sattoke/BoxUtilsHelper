package main

import (
	"archive/zip"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"path/filepath"
	"strconv"
	"strings"
)

// Only open referenced XML parts. Never extract archive paths to disk.
type officePackage struct {
	parts     map[string]*zip.File
	remaining int64
}

var invalidDocument = errors.New("unsupported or malformed Office document")

var (
	errMissingPart = errors.New("diffOfficePart")
	errLimit       = errors.New("diffOfficeLimit")
	errCache       = errors.New("diffOfficeCache")
	errNotZip      = errors.New("diffOfficeZip")
	errStructure   = errors.New("diffOfficeStructure")
	errXML         = errors.New("diffOfficeXML")
)

const xmlBudget = 64 << 20

func (p *officePackage) read(name string, visit func(*xml.Decoder, xml.Token) error) error {
	f := p.parts[name]
	if f == nil {
		return errMissingPart
	}
	if f.UncompressedSize64 > uint64(p.remaining) {
		return errLimit
	}
	p.remaining -= int64(f.UncompressedSize64)
	r, err := f.Open()
	if err != nil {
		return err
	}
	defer r.Close()
	d := xml.NewDecoder(r)
	for {
		tok, err := d.Token()
		if err == io.EOF {
			return nil
		}
		if err != nil {
			return err
		}
		if err = visit(d, tok); err != nil {
			return err
		}
	}
}

func attr(s xml.StartElement, key string) string {
	for _, a := range s.Attr {
		if a.Name.Local == key {
			return a.Value
		}
	}
	return ""
}

func (p *officePackage) links(part string) (map[string]string, error) {
	links := map[string]string{}
	err := p.read(path.Join(path.Dir(part), "_rels", path.Base(part)+".rels"), func(_ *xml.Decoder, t xml.Token) error {
		s, ok := t.(xml.StartElement)
		if ok && s.Name.Local == "Relationship" && attr(s, "TargetMode") != "External" {
			target := attr(s, "Target")
			if path.IsAbs(target) {
				target = strings.TrimPrefix(path.Clean(target), "/")
			} else {
				target = path.Join(path.Dir(part), target)
			}
			links[attr(s, "Id")] = target
		}
		return nil
	})
	return links, err
}

type officePart struct{ name, part string }

// Relationship order and numbered filenames need not match the visible order.
func (p *officePackage) ordered(index, tag string) ([]officePart, error) {
	links, err := p.links(index)
	if err != nil {
		return nil, err
	}
	var list []officePart
	var root xml.Name
	depth := 0
	inList := false
	err = p.read(index, func(_ *xml.Decoder, t xml.Token) error {
		if _, ok := t.(xml.EndElement); ok {
			if depth == 2 {
				inList = false
			}
			depth--
			return nil
		}
		s, ok := t.(xml.StartElement)
		if !ok {
			return nil
		}
		depth++
		if depth == 1 {
			root = s.Name
		}
		if depth == 2 {
			inList = s.Name.Space == root.Space && ((tag == "sldId" && s.Name.Local == "sldIdLst") || (tag == "sheet" && s.Name.Local == "sheets"))
		}
		// Ignore section references such as p14:sldId: they have numeric IDs only.
		if depth != 3 || !inList || s.Name.Space != root.Space || s.Name.Local != tag {
			return nil
		}
		for _, a := range s.Attr {
			if a.Name.Local == "id" && a.Name.Space != "" {
				part := links[a.Value]
				if part == "" || len(list) >= 10000 {
					return invalidDocument
				}
				list = append(list, officePart{attr(s, "name"), part})
				return nil
			}
		}
		return invalidDocument
	})
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		if tag != "sldId" || root.Local != "presentation" {
			return nil, invalidDocument
		}
		for name := range p.parts {
			if path.Dir(name) == "ppt/slides" && strings.HasSuffix(name, ".xml") {
				return nil, invalidDocument
			}
		}
	}
	return list, nil
}

func (p *officePackage) paragraphs(name string, out *strings.Builder) error {
	return p.read(name, func(d *xml.Decoder, t xml.Token) error {
		switch s := t.(type) {
		case xml.StartElement:
			switch s.Name.Local {
			case "t":
				var value string
				if err := d.DecodeElement(&value, &s); err != nil {
					return err
				}
				out.WriteString(value)
			case "tab":
				out.WriteByte('\t')
			case "br", "cr":
				out.WriteByte('\n')
			}
		case xml.EndElement:
			if s.Name.Local == "p" {
				out.WriteByte('\n')
			}
		}
		return nil
	})
}

func (p *officePackage) slides(out *strings.Builder) error {
	slides, err := p.ordered("ppt/presentation.xml", "sldId")
	if err != nil {
		return err
	}
	if len(slides) == 0 {
		out.WriteString("[0 slides]\n")
	}
	for i, s := range slides {
		fmt.Fprintf(out, "[Slide %d]\n", i+1)
		if err = p.paragraphs(s.part, out); err != nil {
			return err
		}
		if p.parts[path.Join(path.Dir(s.part), "_rels", path.Base(s.part)+".rels")] != nil {
			links, err := p.links(s.part)
			if err != nil {
				return err
			}
			for _, part := range links {
				if strings.HasPrefix(part, "ppt/notesSlides/") {
					out.WriteString("[Notes]\n")
					if err = p.paragraphs(part, out); err != nil {
						return err
					}
					break
				}
			}
		}
	}
	return nil
}

func (p *officePackage) sheets(out *strings.Builder) error {
	return p.scanSheets(func(name string) { fmt.Fprintf(out, "[Sheet: %s]\n", name) }, func(c excelCell) {
		fmt.Fprintf(out, "%s\t%s", c.Address, c.Value)
		if c.Formula != "" {
			fmt.Fprintf(out, "\t=%s", c.Formula)
		}
		out.WriteByte('\n')
	})
}

func (p *officePackage) scanSheets(start func(string), add func(excelCell)) error {
	size := 0
	sheets, err := p.ordered("xl/workbook.xml", "sheet")
	if err != nil {
		return err
	}
	var shared []string
	if p.parts["xl/sharedStrings.xml"] != nil {
		var text strings.Builder
		err = p.read("xl/sharedStrings.xml", func(d *xml.Decoder, t xml.Token) error {
			switch s := t.(type) {
			case xml.StartElement:
				if s.Name.Local == "t" {
					var v string
					if err := d.DecodeElement(&v, &s); err != nil {
						return err
					}
					text.WriteString(v)
				}
			case xml.EndElement:
				if s.Name.Local == "si" {
					shared = append(shared, text.String())
					text.Reset()
				}
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	for _, sheet := range sheets {
		start(sheet.name)
		err = p.read(sheet.part, func(d *xml.Decoder, t xml.Token) error {
			s, ok := t.(xml.StartElement)
			if !ok || s.Name.Local != "c" {
				return nil
			}
			var cell struct {
				Value   string   `xml:"v"`
				Formula string   `xml:"f"`
				Inline  string   `xml:"is>t"`
				Runs    []string `xml:"is>r>t"`
			}
			if err := d.DecodeElement(&cell, &s); err != nil {
				return err
			}
			v := cell.Value
			switch attr(s, "t") {
			case "s":
				i, err := strconv.Atoi(v)
				if err != nil || i < 0 || i >= len(shared) {
					return invalidDocument
				}
				v = shared[i]
			case "inlineStr":
				v = cell.Inline + strings.Join(cell.Runs, "")
			case "b":
				if v == "1" {
					v = "TRUE"
				} else {
					v = "FALSE"
				}
			}
			if v != "" || cell.Formula != "" {
				kind := attr(s, "t")
				switch kind {
				case "s", "inlineStr", "str":
					kind = "text"
				case "", "n":
					kind = "number"
				}
				c := excelCell{strings.ToUpper(attr(s, "r")), v, cell.Formula, kind}
				size += len(c.Value) + len(c.Formula) + len(c.Address) + len(c.Kind) + 96
				if size > xmlBudget {
					return errLimit
				}
				add(c)
			}
			return nil
		})
		if err != nil {
			return err
		}
	}
	return nil
}

func readOffice(src string, visit func(*officePackage) error) error {
	z, err := zip.OpenReader(src)
	if err != nil {
		if errors.Is(err, zip.ErrFormat) {
			return errNotZip
		}
		return errCache
	}
	defer z.Close()
	p := officePackage{map[string]*zip.File{}, xmlBudget}
	for _, f := range z.File {
		p.parts[f.Name] = f
	}
	switch err := visit(&p); err {
	case nil, errMissingPart, errLimit:
		return err
	case invalidDocument:
		return errStructure
	default:
		return errXML
	}
}

func extractOffice(src, dst string) error {
	var out strings.Builder
	err := readOffice(src, func(p *officePackage) error {
		switch strings.ToLower(filepath.Ext(src)) {
		case ".docx":
			return p.paragraphs("word/document.xml", &out)
		case ".pptx":
			return p.slides(&out)
		case ".xlsx":
			return p.sheets(&out)
		}
		return invalidDocument
	})
	if err != nil {
		return err
	}
	if os.WriteFile(dst, []byte(out.String()), 0600) != nil {
		return errCache
	}
	return nil
}
