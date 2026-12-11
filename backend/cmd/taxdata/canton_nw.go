package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// nidwaldenYear is the list's title: "Steuerfüsse 2026 (natürliche Personen)".
var nidwaldenYear = regexp.MustCompile(`Steuerfüsse\s+(\d{4})\s+\(natürliche\s+Personen\)`)

// nidwaldenCanton is the canton's net multiplier in hundredths of a percent of the simple tax: 2.66 units less the
// rebate of 0.05 for 2026, 2.61. Landratsbeschluss NG 521.2 and Art. 3a StG; the tax code holds it too.
var nidwaldenCanton = map[int]int64{2026: 261_00}

// Nidwalden reads the list "Steuerfüsse … (natürliche Personen)" of the Nidwalden tax administration, as
// "pdftotext -layout" writes it: one municipality row with the net totals and the ordentliche and Rabatt figures of
// the canton, the municipality and the two churches, and indented rows for parts with a chapel parish of their own.
// The rebates are taken off each figure; the totals add up net. No Christ Catholic church levies a tax.
func Nidwalden(download []byte, year int, places map[string]int) ([]line, error) {
	if err := of(download, nidwaldenYear, year); err != nil {
		return nil, err
	}
	want, ok := nidwaldenCanton[year]
	if !ok {
		return nil, fmt.Errorf("no canton multiplier for %d", year)
	}
	number := func(v string) bool {
		_, err := strconv.ParseFloat(strings.ReplaceAll(v, ",", "."), 64)
		return err == nil
	}
	units := func(v string) (int64, error) {
		return hundredths(v, 100)
	}
	net := func(ord, rabatt string, what string) (int64, error) {
		o, err := units(ord)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", what, err)
		}
		r, err := units(rabatt)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", what, err)
		}
		return o - r, nil
	}
	var lines []line
	current := -1
	for text := range strings.SplitSeq(string(download), "\n") {
		raw := strings.TrimRight(text, "\r")
		trimmed := strings.TrimSpace(raw)
		if trimmed == "" {
			continue
		}
		fields := strings.Fields(trimmed)
		var figures []string
		first := -1
		for i, f := range fields {
			if number(f) {
				if first < 0 {
					first = i
				}
				figures = append(figures, f)
			}
		}
		if len(figures) != 11 || first <= 0 {
			continue
		}
		name := strings.Join(fields[:first], " ")
		part := raw[0] == ' ' || raw[0] == '\t'
		canton, err := net(figures[3], figures[4], name+": the canton's")
		if err != nil {
			return nil, err
		}
		if canton != want {
			return nil, fmt.Errorf("%s: the canton's net multiplier is %d, want %d", name, canton, want)
		}
		municipality, err := net(figures[5], figures[6], name+": the municipality's")
		if err != nil {
			return nil, err
		}
		catholic, err := net(figures[7], figures[8], name+": the Catholic parish's")
		if err != nil {
			return nil, err
		}
		reformed, err := net(figures[9], figures[10], name+": the Reformed parish's")
		if err != nil {
			return nil, err
		}
		totalCatholic, err := units(figures[0])
		if err != nil {
			return nil, fmt.Errorf("%s: the Catholic total: %w", name, err)
		}
		totalReformed, err := units(figures[1])
		if err != nil {
			return nil, fmt.Errorf("%s: the Reformed total: %w", name, err)
		}
		without, err := units(figures[2])
		if err != nil {
			return nil, fmt.Errorf("%s: the total without church: %w", name, err)
		}
		if canton+municipality+catholic != totalCatholic {
			return nil, fmt.Errorf("%s: canton, municipality and Catholic parish are not the Catholic total", name)
		}
		if canton+municipality+reformed != totalReformed {
			return nil, fmt.Errorf("%s: canton, municipality and Reformed parish are not the Reformed total", name)
		}
		if canton+municipality != without {
			return nil, fmt.Errorf("%s: canton and municipality are not the total without church", name)
		}
		if part {
			if current < 0 {
				return nil, fmt.Errorf("%s: a part before any municipality", name)
			}
			if catholic != lines[current].Catholic || reformed != lines[current].Reformed {
				lines[current].Varies = true
			}
			continue
		}
		n, err := named(places, "NW", name, nil)
		if err != nil {
			return nil, err
		}
		lines = append(lines, line{Number: n, Municipality: municipality, Reformed: reformed, Catholic: catholic})
		current = len(lines) - 1
	}
	return lines, complete(lines, places)
}
