package main

import (
	"archive/zip"
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"
)

// Several cantons publish their multipliers as an Excel workbook only. A workbook is a zip of XML files; what is
// read here is the text and the numbers of one sheet, which is all those lists hold.

// sheet reads the sheet of that name: one map per row, by column letter ("A", "B", …). Empty cells are absent.
func sheet(workbook []byte, name string) ([]map[string]string, error) {
	z, err := zip.NewReader(bytes.NewReader(workbook), int64(len(workbook)))
	if err != nil {
		return nil, fmt.Errorf("no workbook: %w", err)
	}
	var book struct {
		Sheets []struct {
			Name string `xml:"name,attr"`
			ID   string `xml:"http://schemas.openxmlformats.org/officeDocument/2006/relationships id,attr"`
		} `xml:"sheets>sheet"`
	}
	if err := part(z, "xl/workbook.xml", &book); err != nil {
		return nil, err
	}
	var rels struct {
		Relationships []struct {
			ID     string `xml:"Id,attr"`
			Target string `xml:"Target,attr"`
		} `xml:"Relationship"`
	}
	if err := part(z, "xl/_rels/workbook.xml.rels", &rels); err != nil {
		return nil, err
	}
	file := ""
	for _, s := range book.Sheets {
		if s.Name != name {
			continue
		}
		for _, r := range rels.Relationships {
			if r.ID == s.ID {
				// A target is relative to the workbook's folder, or from the root with a leading slash.
				if abs, ok := strings.CutPrefix(r.Target, "/"); ok {
					file = path.Clean(abs)
				} else {
					file = path.Join("xl", r.Target)
				}
			}
		}
	}
	if file == "" {
		return nil, fmt.Errorf("no sheet %q", name)
	}
	// Texts are kept once for the whole workbook and referred to by their place; a workbook of numbers and inline
	// texts alone has no such part.
	var shared struct {
		Items []struct {
			Texts []string `xml:"t"`
			Runs  []string `xml:"r>t"`
		} `xml:"si"`
	}
	if err := part(z, "xl/sharedStrings.xml", &shared); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	var data struct {
		Rows []struct {
			Cells []struct {
				Ref    string `xml:"r,attr"`
				Type   string `xml:"t,attr"`
				Value  string `xml:"v"`
				Inline string `xml:"is>t"`
			} `xml:"c"`
		} `xml:"sheetData>row"`
	}
	if err := part(z, file, &data); err != nil {
		return nil, err
	}
	rows := make([]map[string]string, 0, len(data.Rows))
	for _, r := range data.Rows {
		row := map[string]string{}
		for _, c := range r.Cells {
			v := c.Value
			switch c.Type {
			case "s":
				var n int
				if _, err := fmt.Sscan(v, &n); err != nil || n < 0 || n >= len(shared.Items) {
					return nil, fmt.Errorf("cell %s: no text %q", c.Ref, v)
				}
				v = strings.Join(append(shared.Items[n].Texts, shared.Items[n].Runs...), "")
			case "inlineStr":
				v = c.Inline
			}
			if v = strings.TrimSpace(v); v != "" {
				row[strings.TrimRight(c.Ref, "0123456789")] = v
			}
		}
		rows = append(rows, row)
	}
	return rows, nil
}

func part(z *zip.Reader, name string, into any) error {
	f, err := z.Open(name)
	if err != nil {
		return fmt.Errorf("workbook: %w", err)
	}
	defer func() { _ = f.Close() }()
	raw, err := io.ReadAll(f)
	if err != nil {
		return fmt.Errorf("workbook: %s: %w", name, err)
	}
	if err := xml.Unmarshal(raw, into); err != nil {
		return fmt.Errorf("workbook: %s: %w", name, err)
	}
	return nil
}

// column finds the letter of the column whose header fits, in the first row that has one.
func column(rows []map[string]string, fits func(header string) bool) (letter string, row int, ok bool) {
	for i, r := range rows {
		for l, v := range r {
			if fits(v) {
				return l, i, true
			}
		}
	}
	return "", 0, false
}
