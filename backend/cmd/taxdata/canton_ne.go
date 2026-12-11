package main

import (
	"fmt"
	"strconv"
	"strings"
)

// neuchatelCanton is the canton's coefficient in hundredths of a percent of the base tax: 124 percent for 2026, as
// the decree fixes it for 2025 and 2026 (RSN 631.00). The tax code holds it too.
var neuchatelCanton = map[int]int64{2026: 124_00}

// neuchatelAliases is the names the list writes otherwise than the directory, by place.
var neuchatelAliases = map[string]string{}

// Neuchatel reads the page "Coefficients et barèmes" of the Neuchâtel contributions service: the table of communal
// coefficients for the years, one row per commune and a row "État". A commune merged away reads "Voir sous …" for the
// year it no longer exists. The cells carry zero-width spaces.
func Neuchatel(download []byte, year int, places map[string]int) ([]line, error) {
	want, ok := neuchatelCanton[year]
	if !ok {
		return nil, fmt.Errorf("no canton coefficient for %d", year)
	}
	clean := func(v string) string {
		return strings.TrimSpace(strings.ReplaceAll(v, "\u200b", ""))
	}
	rows := rowsOf(string(download))
	header, column := -1, -1
	for i, row := range rows {
		if len(row) >= 2 && clean(row[0]) == "No" && clean(row[1]) == "Commune" {
			for c, cell := range row {
				if clean(cell) == strconv.Itoa(year) {
					header, column = i, c
					break
				}
			}
			if column >= 0 {
				break
			}
		}
	}
	if column < 0 {
		return nil, fmt.Errorf("no column for %d", year)
	}
	var lines []line
	for _, row := range rows[header+1:] {
		if len(row) >= 2 && clean(row[0]) == "No" && clean(row[1]) == "Commune" {
			break
		}
		if len(row) <= column {
			continue
		}
		name, cell := clean(row[1]), clean(row[column])
		if name == "État" {
			v, err := hundredths(cell, 1)
			if err != nil {
				return nil, fmt.Errorf("the state's coefficient: %w", err)
			}
			if v != want {
				return nil, fmt.Errorf("the state's coefficient is %s, want %d", cell, want)
			}
			continue
		}
		v, err := hundredths(cell, 1)
		if err != nil {
			// A commune merged into another says where it went; anything else is no figure.
			if strings.HasPrefix(cell, "Voir sous") {
				continue
			}
			return nil, fmt.Errorf("%s: %q is no coefficient", name, cell)
		}
		n, err := named(places, "NE", name, neuchatelAliases)
		if err != nil {
			return nil, err
		}
		lines = append(lines, line{Number: n, Municipality: v})
	}
	return lines, complete(lines, places)
}
