package main

import (
	"bufio"
	_ "embed"
	"encoding/csv"
	"errors"
	"fmt"
	"html/template"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

//go:embed report.html
var reportHTML string

type excelCell struct {
	Address, Value, Formula, Kind string
}
type worksheet map[string]excelCell
type workbook map[string]worksheet

func readWorkbook(file string) (workbook, error) {
	book := workbook{}
	info, err := os.Stat(file)
	if err != nil || !info.Mode().IsRegular() {
		return nil, errCache
	}
	if info.Size() == 0 {
		return book, nil
	}
	err = readOffice(file, func(p *officePackage) error {
		var sheet worksheet
		invalid := false
		err := p.scanSheets(func(name string) {
			if name == "" || book[name] != nil || len(name) > 256 {
				invalid = true
			}
			sheet = worksheet{}
			book[name] = sheet
		}, func(cell excelCell) {
			if _, ok := sheet[cell.Address]; ok || cell.Address == "" {
				invalid = true
			}
			sheet[cell.Address] = cell
		})
		if invalid {
			return invalidDocument
		}
		return err
	})
	return book, err
}

func keysOfBoth[V any](a, b map[string]V) []string {
	keys := make([]string, 0, len(a))
	for k := range a {
		keys = append(keys, k)
	}
	for k := range b {
		if _, ok := a[k]; !ok {
			keys = append(keys, k)
		}
	}
	return keys
}

// Sort by worksheet row and then column, including Z before AA.
func coordinates(ref string) (int, int) {
	col := 0
	for i, ch := range ref {
		if ch < 'A' || ch > 'Z' {
			row, _ := strconv.Atoi(ref[i:])
			return row, col
		}
		col = col*26 + int(ch-'A') + 1
	}
	return 0, col
}
func addresses(a, b worksheet) []string {
	keys := keysOfBoth(a, b)
	sort.Slice(keys, func(i, j int) bool {
		r, c := coordinates(keys[i])
		s, d := coordinates(keys[j])
		if r != s {
			return r < s
		}
		if c != d {
			return c < d
		}
		return keys[i] < keys[j]
	})
	return keys
}

func sheetFilename(index int, name string) string {
	clean := strings.Map(func(r rune) rune {
		if r < 32 || strings.ContainsRune(`<>:"/\|?*`, r) {
			return '_'
		}
		return r
	}, name)
	return fmt.Sprintf("%03d_%.48s.tsv", index+1, clean)
}

// Escape potential spreadsheet formulas in exported text, including values
// with leading whitespace. Preserve ordinary negative numeric cells.
func tsvLiteral(value string) string {
	trimmed := strings.TrimSpace(value)
	if trimmed != "" && strings.ContainsAny(trimmed[:1], "=+-@") {
		if _, err := strconv.ParseFloat(trimmed, 64); err != nil {
			return "'" + value
		}
	}
	return value
}

var errGridLimit = errors.New("diffGridLimit")

// A sparse worksheet can expand to billions of delimiters. Bound the
// combined grid area independently of the input XML size.
const maxGridCells int64 = 64 << 20

func gridExtent(sheet worksheet) (height, width int, err error) {
	for ref := range sheet {
		row, col := coordinates(ref)
		if row < 1 || row > 1048576 || col < 1 || col > 16384 {
			return 0, 0, errStructure
		}
		if row > height {
			height = row
		}
		if col > width {
			width = col
		}
	}
	return
}

// Each logical TSV record corresponds to the same row in Excel, starting
// at A1. Only allocate one output row, even for a mostly empty worksheet.
func writeTSV(file string, sheet worksheet, width int, formulas bool) error {
	f, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return errCache
	}
	buf := bufio.NewWriter(f)
	w := csv.NewWriter(buf)
	w.Comma = '\t'
	fields := make([]string, width)
	current := 1
	failed := false
	emit := func() {
		if width == 1 && fields[0] == "" {
			// A bare empty line may be skipped by a delimited text reader.
			if _, e := buf.WriteString("\"\"\n"); e != nil {
				failed = true
			}
		} else if w.Write(fields) != nil {
			failed = true
		}
		for i := range fields {
			fields[i] = ""
		}
		current++
	}
	for _, ref := range addresses(sheet, nil) {
		row, col := coordinates(ref)
		for current < row && !failed {
			emit()
		}
		if failed {
			break
		}
		c := sheet[ref]
		value := c.Value
		if formulas && c.Formula != "" {
			value = "=" + c.Formula
		}
		fields[col-1] = tsvLiteral(value)
	}
	if len(sheet) > 0 && !failed {
		emit()
	}
	w.Flush()
	err = f.Close()
	if failed || err != nil || w.Error() != nil {
		return errCache
	}
	return nil
}

type change struct {
	Sheet, Address, Type string
	Before, After        *excelCell
}
type excelReport struct {
	Files   [2]string
	Sheets  []string
	Changes []change
}

func changesFor(books [2]workbook, names []string) []change {
	result := []change{}
	for _, name := range names {
		a, b := books[0][name], books[1][name]
		if a == nil || b == nil {
			kind := "sheetAdded"
			if b == nil {
				kind = "sheetRemoved"
			}
			result = append(result, change{name, "", kind, nil, nil})
		}
		for _, addr := range addresses(a, b) {
			x, xok := a[addr]
			y, yok := b[addr]
			if x == y {
				continue
			}
			c := change{name, addr, "value", &x, &y}
			switch {
			case !xok:
				c.Before = nil
				c.Type = "added"
			case !yok:
				c.After = nil
				c.Type = "removed"
			case x.Formula != y.Formula:
				c.Type = "formula"
			case x.Kind != y.Kind:
				c.Type = "type"
			}
			result = append(result, c)
		}
	}
	return result
}

func writeReport(path string, data excelReport) error {
	t, err := template.New("report").Parse(reportHTML)
	if err != nil {
		return err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
	if err != nil {
		return err
	}
	err = t.Execute(f, data)
	closeErr := f.Close()
	if err != nil {
		return err
	}
	return closeErr
}

func compareExcel(mode string, files [2]string, dir string, versions []string) ([2]string, error) {
	var books [2]workbook
	var result [2]string
	var labels [2]string
	for i, src := range files {
		book, err := readWorkbook(src)
		if err != nil {
			return result, comparisonError{err, i + 1}
		}
		books[i] = book
		labels[i] = filepath.Base(src)
		if len(versions) == 2 {
			labels[i] += " · " + versions[i]
		}
	}
	names := keysOfBoth(books[0], books[1])
	sort.Strings(names)
	if mode == "cells" {
		result[0] = filepath.Join(dir, "BoxUtils-Excel.html")
		if writeReport(result[0], excelReport{labels, names, changesFor(books, names)}) != nil {
			return result, errCache
		}
		return result, nil
	}
	// Assign numbers from the same union so insertions never shift one side only.
	for i, side := range []string{"left", "right"} {
		result[i] = filepath.Join(dir, side)
		if os.Mkdir(result[i], 0700) != nil {
			return result, errCache
		}
	}
	remaining := maxGridCells
	for idx, name := range names {
		width, rows := 0, 0
		for i, book := range books {
			h, w, err := gridExtent(book[name])
			if err != nil {
				return result, comparisonError{err, i + 1}
			}
			rows += h
			if w > width {
				width = w
			}
		}
		// Use the same width on both sides so adding a column does not
		// introduce a delimiter-only change on every other row.
		remaining -= int64(width) * int64(rows)
		if remaining < 0 {
			return result, errGridLimit
		}
		for i, book := range books {
			if sheet, ok := book[name]; ok {
				file := filepath.Join(result[i], sheetFilename(idx, name))
				if err := writeTSV(file, sheet, width, mode == "sheetFormulas"); err != nil {
					return result, comparisonError{err, i + 1}
				}
			}
		}
	}
	return result, nil
}
