package main

import (
	"fmt"
	"regexp"
	"strings"
)

// uriYear is the list's title: "Steuersätze 2026 für die Kantons- und Gemeindesteuern der natürlichen Personen".
var uriYear = regexp.MustCompile(`Steuersätze\s+(\d{4})\s+für\s+die\s+Kantons-`)

// Ur reads the table of the Uri tax office's "Steuersätze … für die Kantons- und Gemeindesteuern der natürlichen
// Personen", as "pdftotext -layout" writes it: one row per municipality with the canton's multiplier, the
// municipality's and the Roman Catholic parish's in percent. The canton's multiplier is 100 in every row. The
// Reformed Landeskirche's rate stands once for the whole canton; Uri has no Christ Catholic church. A municipality
// whose Catholic parish is split into parts carries a footnote digit on its name, and the parts follow below with a
// multiplier of their own: where one differs from the municipality's, the municipality varies. The municipality's own
// row gives the figures.
func Ur(download []byte, year int, places map[string]int) ([]line, error) {
	if err := of(download, uriYear, year); err != nil {
		return nil, err
	}
	var lines []line
	byFootnote := map[string]int{}
	reformed := int64(-1)
	footnote := ""
	for text := range strings.SplitSeq(string(download), "\n") {
		trimmed := strings.TrimSpace(strings.TrimRight(text, "\r"))
		if trimmed == "" {
			continue
		}
		fields := strings.Fields(trimmed)
		switch {
		case len(fields) == 1 && len(fields[0]) == 1 && fields[0][0] >= '1' && fields[0][0] <= '9':
			footnote = fields[0]
		case strings.HasPrefix(trimmed, "Evangelisch-reformierte Landeskirche Uri"):
			if len(fields) < 4 {
				return nil, fmt.Errorf("the Reformed Landeskirche's line is incomplete")
			}
			v, err := hundredths(fields[3], 1)
			if err != nil {
				return nil, fmt.Errorf("the Reformed Landeskirche: %w", err)
			}
			reformed = v
		case len(fields) == 12:
			canton, err := hundredths(fields[1], 1)
			if err != nil {
				return nil, fmt.Errorf("%s: the canton's multiplier: %w", fields[0], err)
			}
			if canton != 100_00 {
				return nil, fmt.Errorf("%s: the canton's multiplier is %s, want 100", fields[0], fields[1])
			}
			name := fields[0]
			note := ""
			if last := name[len(name)-1]; last >= '0' && last <= '9' {
				note = string(last)
				name = name[:len(name)-1]
			}
			number, err := named(places, "UR", name, nil)
			if err != nil {
				return nil, err
			}
			municipality, err := hundredths(fields[4], 1)
			if err != nil {
				return nil, fmt.Errorf("%s: the municipality's multiplier: %w", name, err)
			}
			catholic, err := hundredths(fields[7], 1)
			if err != nil {
				return nil, fmt.Errorf("%s: the Catholic parish's multiplier: %w", name, err)
			}
			if note != "" {
				byFootnote[note] = len(lines)
			}
			lines = append(lines, line{Number: number, Municipality: municipality, Catholic: catholic})
		case len(fields) == 4 && footnote != "":
			i, ok := byFootnote[footnote]
			if !ok {
				return nil, fmt.Errorf("%q: no municipality with footnote %s", fields[0], footnote)
			}
			catholic, err := hundredths(fields[1], 1)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", fields[0], err)
			}
			if catholic != lines[i].Catholic {
				lines[i].Varies = true
			}
		}
	}
	if reformed < 0 {
		return nil, fmt.Errorf("no Reformed Landeskirche")
	}
	for i := range lines {
		lines[i].Reformed = reformed
	}
	return lines, complete(lines, places)
}
