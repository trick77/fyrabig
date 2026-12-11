package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// schaffhausenYear is the list's title: "Steuerfüsse 2026".
var schaffhausenYear = regexp.MustCompile(`Steuerfüsse\s+(\d{4})`)

// schaffhausenCanton is the canton's multiplier in hundredths of a percent of the simple tax, as the list's row
// "Kanton" gives it: 76 for natural persons in 2026 (Kantonsrat, 17 November 2025). The tax code holds it too.
var schaffhausenCanton = map[int]int64{2026: 76_00}

// schaffhausenAliases is the names the list writes otherwise than the directory, by place: "Neuhausen" for Neuhausen
// am Rheinfall.
var schaffhausenAliases = map[string]string{"NEUHAUSEN": "Neuhausen am Rheinfall"}

// Schaffhausen reads the list "Steuerfüsse …" of the Schaffhausen tax administration, as "pdftotext -layout" writes
// it: one row per municipality with the natural and legal persons' multipliers, the Reformed, Catholic and Christ
// Catholic parishes', and a row "Kanton" for the canton itself. The Reformed cell of five municipalities names two
// parts ("B12/G10"); its figure is the first part's, and the municipality varies when the two differ. A footnote letter
// may follow the row or stand on the line above.
func Schaffhausen(download []byte, year int, places map[string]int) ([]line, error) {
	if err := of(download, schaffhausenYear, year); err != nil {
		return nil, err
	}
	want, ok := schaffhausenCanton[year]
	if !ok {
		return nil, fmt.Errorf("no canton multiplier for %d", year)
	}
	number := func(v string) bool {
		_, err := strconv.ParseFloat(strings.ReplaceAll(v, ",", "."), 64)
		return err == nil
	}
	figure := func(cell string) (int64, error) {
		at := strings.IndexFunc(cell, func(r rune) bool { return r >= '0' && r <= '9' })
		if at < 0 {
			return 0, fmt.Errorf("%q is no figure", cell)
		}
		return hundredths(cell[at:], 1)
	}
	var lines []line
	haveCanton := false
	for text := range strings.SplitSeq(string(download), "\n") {
		trimmed := strings.TrimSpace(strings.TrimRight(text, "\r"))
		if trimmed == "" {
			continue
		}
		fields := strings.Fields(trimmed)
		if fields[0] == "Kanton" && len(fields) == 3 && number(fields[1]) {
			v, err := hundredths(fields[1], 1)
			if err != nil {
				return nil, fmt.Errorf("the canton's multiplier: %w", err)
			}
			if v != want {
				return nil, fmt.Errorf("the canton's multiplier is %d, want %d", v, want)
			}
			haveCanton = true
			continue
		}
		at := -1
		for i, f := range fields {
			if number(f) {
				at = i
				break
			}
		}
		if at <= 0 || len(fields) < at+5 {
			continue
		}
		name := strings.Join(fields[:at], " ")
		municipality, err := hundredths(fields[at], 1)
		if err != nil {
			return nil, fmt.Errorf("%s: the municipality's multiplier: %w", name, err)
		}
		// A footnote letter may stand between the Reformed cell and the Catholic figure.
		var values []string
		for _, f := range fields[at+3:] {
			if len(f) == 2 && f[0] >= 'a' && f[0] <= 'z' && f[1] == ')' {
				continue
			}
			values = append(values, f)
		}
		if len(values) < 2 {
			return nil, fmt.Errorf("%s: no Catholic and Christ Catholic figures", name)
		}
		catholic, err := hundredths(values[0], 1)
		if err != nil {
			return nil, fmt.Errorf("%s: the Catholic parish's: %w", name, err)
		}
		christCatholic, err := hundredths(values[1], 1)
		if err != nil {
			return nil, fmt.Errorf("%s: the Christ Catholic parish's: %w", name, err)
		}
		cell := fields[at+2]
		parts := strings.Split(cell, "/")
		if len(parts) > 2 {
			return nil, fmt.Errorf("%s: %q is neither a figure nor two parts", name, cell)
		}
		reformed, err := figure(parts[0])
		if err != nil {
			return nil, fmt.Errorf("%s: the Reformed parish's: %w", name, err)
		}
		second := reformed
		if len(parts) == 2 {
			if second, err = figure(parts[1]); err != nil {
				return nil, fmt.Errorf("%s: the Reformed parish's: %w", name, err)
			}
		}
		n, err := named(places, "SH", name, schaffhausenAliases)
		if err != nil {
			return nil, err
		}
		lines = append(lines, line{Number: n, Municipality: municipality, Reformed: reformed, Catholic: catholic,
			ChristCatholic: christCatholic, Varies: reformed != second})
	}
	if !haveCanton {
		return nil, fmt.Errorf("no canton row")
	}
	return lines, complete(lines, places)
}
