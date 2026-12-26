package main

import (
	"encoding/csv"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func sampleBook(t *testing.T, content string) string {
	t.Helper()
	return document(t, "xlsx", map[string]string{
		"xl/workbook.xml":            `<workbook xmlns:r="r"><sheets><sheet name="営業" r:id="r1"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships><Relationship Id="r1" Target="worksheets/sheet1.xml"/></Relationships>`,
		"xl/worksheets/sheet1.xml":   "<worksheet><sheetData><row>" + content + "</row></sheetData></worksheet>",
	})
}

func TestExcelChanges(t *testing.T) {
	left := sampleBook(t, `<c r="A1"><v>1</v></c><c r="B1"><v>4</v></c><c r="Z1"><f>2+2</f><v>4</v></c><c r="AA1"><v>1</v></c><c r="D10"><v>10</v></c>`)
	right := sampleBook(t, `<c r="A1"><v>1</v></c><c r="B1"><v>5</v></c><c r="Z1"><f>1+3</f><v>4</v></c><c r="AA1" t="inlineStr"><is><t>1</t></is></c><c r="D2"><v>7</v></c>`)
	a, err := readWorkbook(left)
	if err != nil {
		t.Fatal(err)
	}
	b, err := readWorkbook(right)
	if err != nil {
		t.Fatal(err)
	}
	rows := changesFor([2]workbook{a, b}, []string{"営業"})
	var got []string
	for _, r := range rows {
		got = append(got, r.Address+"="+r.Type)
	}
	if strings.Join(got, ",") != "B1=value,Z1=formula,AA1=type,D2=added,D10=removed" {
		t.Fatal(got)
	}
	if len(changesFor([2]workbook{a, a}, []string{"営業"})) != 0 {
		t.Fatal("identical cells")
	}
	if len(changesFor([2]workbook{a, {}}, []string{"営業"})) != 6 {
		t.Fatal("missing deleted sheet")
	}
}

func TestExcelOutputs(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("LocalAppData", dir)
	zero := filepath.Join(dir, "blank.xlsx")
	if err := os.WriteFile(zero, nil, 0600); err != nil {
		t.Fatal(err)
	}
	full := sampleBook(t, `<c r="A1" t="inlineStr"><is><t>&lt;/script&gt;&lt;script&gt;alert(1)&lt;/script&gt;</t></is></c><c r="B2"><f>1+2</f><v>3</v></c>`)
	files := [2]string{zero, full}
	paths, _, err := prepareComparison("sheets", files)
	if err != nil {
		t.Fatal(err)
	}
	if entries, err := os.ReadDir(paths[0]); err != nil || len(entries) != 0 {
		t.Fatal("expected empty folder")
	}
	data, err := os.ReadFile(filepath.Join(paths[1], "001_営業.tsv"))
	if err != nil || !strings.Contains(string(data), "\n\t3\n") {
		t.Fatal(err, string(data))
	}
	report, _, err := prepareComparison("cells", files, "V1", "V2")
	if err != nil {
		t.Fatal(err)
	}
	html, err := os.ReadFile(report[0])
	if err != nil || strings.Contains(string(html), "<script>alert(1)") || !strings.Contains(string(html), "sheetAdded") {
		t.Fatal("unsafe or missing data")
	}
	if _, _, err := prepareComparison("cells", [2]string{zero, "other.docx"}); err == nil {
		t.Fatal("accepted invalid format")
	}
}

func TestExcelLive(t *testing.T) {
	base := os.Getenv("BOXUTILS_EXCEL_FIXTURES")
	if base == "" {
		t.Skip("optional two-workbook test")
	}
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("LocalAppData", dir)
	files := [2]string{filepath.Join(base, "v1.xlsx"), filepath.Join(base, "v2.xlsx")}
	folders, _, err := prepareComparison("sheets", files)
	if err != nil {
		t.Fatal(err)
	}
	for _, folder := range folders {
		for _, name := range []string{"001_在庫管理.tsv", "002_売上管理.tsv"} {
			if _, err := os.Stat(filepath.Join(folder, name)); err != nil {
				t.Fatal(err)
			}
		}
	}
	formulas, _, err := prepareComparison("sheetFormulas", files)
	if err != nil {
		t.Fatal(err)
	}
	for i, folder := range folders {
		for _, item := range []struct{ path, expected string }{
			{folder, []string{"200", "360"}[i]},
			{formulas[i], []string{"'=B2*2", "'=B2*3"}[i]},
		} {
			content, err := os.ReadFile(filepath.Join(item.path, "002_売上管理.tsv"))
			if err != nil {
				t.Fatal(err)
			}
			r := csv.NewReader(strings.NewReader(string(content)))
			r.Comma = '\t'
			records, err := r.ReadAll()
			if err != nil || len(records) < 2 || len(records[1]) != 4 || records[1][3] != item.expected {
				t.Fatalf("D2: %v %q", err, records)
			}
		}
	}
	report, _, err := prepareComparison("cells", files, "V1", "V2")
	if err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(report[0])
	if err != nil || !strings.Contains(string(data), "B2*3") {
		t.Fatal("formula not found")
	}
	if dst := os.Getenv("BOXUTILS_EXCEL_PREVIEW"); dst != "" {
		if err := os.WriteFile(dst, data, 0600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestSheetGrid(t *testing.T) {
	dir := t.TempDir()
	t.Setenv("XDG_CACHE_HOME", dir)
	t.Setenv("LocalAppData", dir)
	left := sampleBook(t, `<c r="C3"><f>A3*2</f><v>10</v></c><c r="A3"><v>5</v></c><c r="B1" t="inlineStr"><is><t>日本語&#9;&quot;A&quot;&#10;B</t></is></c>`)
	right := sampleBook(t, `<c r="D3"><v>9</v></c><c r="A3"><v>5</v></c><c r="C3"><f>A3+5</f><v>10</v></c>`)
	for _, mode := range []string{"sheets", "sheetFormulas"} {
		paths, _, err := prepareComparison(mode, [2]string{left, right})
		if err != nil {
			t.Fatal(err)
		}
		for i, path := range paths {
			b, err := os.ReadFile(filepath.Join(path, "001_営業.tsv"))
			if err != nil {
				t.Fatal(err)
			}
			reader := csv.NewReader(strings.NewReader(string(b)))
			reader.Comma = '\t'
			reader.FieldsPerRecord = 4
			rows, err := reader.ReadAll()
			if err != nil || len(rows) != 3 {
				t.Fatalf("%v %q", err, b)
			}
			if i == 0 && rows[0][1] != "日本語\t\"A\"\nB" {
				t.Fatal(rows)
			}
			want := "10"
			if mode == "sheetFormulas" {
				want = []string{"'=A3*2", "'=A3+5"}[i]
			}
			if strings.Join(rows[1], "") != "" || rows[2][0] != "5" || rows[2][1] != "" || rows[2][2] != want || rows[2][3] != []string{"", "9"}[i] {
				t.Fatal(rows)
			}
		}
	}
	one := sampleBook(t, `<c r="A3"><v>4</v></c>`)
	paths, _, err := prepareComparison("sheets", [2]string{one, one})
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(filepath.Join(paths[0], "001_営業.tsv"))
	if err != nil || string(b) != "\"\"\n\"\"\n4\n" {
		t.Fatalf("single column: %q %v", b, err)
	}
	sparse := sampleBook(t, `<c r="XFD1048576"><v>1</v></c>`)
	if _, _, err := prepareComparison("sheets", [2]string{one, sparse}); err != errGridLimit {
		t.Fatal(err)
	}
}
