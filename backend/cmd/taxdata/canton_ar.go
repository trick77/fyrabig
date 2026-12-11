package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// appenzellOuterYear is the list's title: "Steuerfüsse 2026 natürliche Personen".
var appenzellOuterYear = regexp.MustCompile(`Steuerfüsse\s+(\d{4})\s+natürliche\s+Personen`)

// appenzellOuterState is the canton's multiplier in hundredths of a percent of the simple tax: 3.30 units for 2026.
// Kantonale Steuerverwaltung, "Steuerfüsse 2026 natürliche Personen". The tax code holds it too.
var appenzellOuterState = map[int]int64{2026: 330_00}

// appenzellOuterPart is a Catholic parish's line in a municipality whose parish is split: its multiplier and the total
// it has to add up to.
type appenzellOuterPart struct {
	name         string
	units, total int64
}

// AppenzellOuter reads the list "Steuerfüsse … natürliche Personen" of the Appenzell Ausserrhoden tax administration,
// as "pdftotext -layout" writes it: one row per municipality with its political multiplier, the Reformed and the
// Catholic parish's, and the three totals; the canton's 3.30 units are part of them. Three municipalities belong to
// two Catholic parishes: their own line carries no Catholic figure, and the parishes' lines stand above and below it.
func AppenzellOuter(download []byte, year int, places map[string]int) ([]line, error) {
	if err := of(download, appenzellOuterYear, year); err != nil {
		return nil, err
	}
	state, ok := appenzellOuterState[year]
	if !ok {
		return nil, fmt.Errorf("no canton multiplier for %d", year)
	}
	text := string(download)
	if i := strings.Index(text, "In diesen Ansätzen"); i >= 0 {
		text = text[:i]
	}
	page := text
	cantonFigure := int64(-1)
	var lines []line
	var pending *appenzellOuterPart
	open := -1
	number := func(v string) bool {
		_, err := strconv.ParseFloat(strings.ReplaceAll(v, ",", "."), 64)
		return err == nil
	}
	units := func(v, what string) (int64, error) {
		n, err := hundredths(v, 100)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", what, err)
		}
		return n, nil
	}
	for text := range strings.SplitSeq(page, "\n") {
		trimmed := strings.TrimSpace(text)
		if trimmed == "" {
			continue
		}
		fields := strings.Fields(trimmed)
		if strings.HasPrefix(trimmed, "Kantonaler Steuerfuss:") {
			if len(fields) < 3 {
				return nil, fmt.Errorf("no canton multiplier")
			}
			v, err := units(fields[2], "the canton's multiplier")
			if err != nil {
				return nil, err
			}
			cantonFigure = v
			continue
		}
		var at []int
		for i, f := range fields {
			if number(f) {
				at = append(at, i)
			}
		}
		switch len(at) {
		case 6:
			// A municipality with one parish of each confession: name, municipality, Reformed name and units,
			// Catholic name and units, the three totals.
			name := strings.Join(fields[:at[0]], " ")
			municipality, err := units(fields[at[0]], name+": the municipality's")
			if err != nil {
				return nil, err
			}
			reformed, err := units(fields[at[1]], name+": the Reformed parish's")
			if err != nil {
				return nil, err
			}
			catholic, err := units(fields[at[2]], name+": the Catholic parish's")
			if err != nil {
				return nil, err
			}
			totalReformed, err := units(fields[at[3]], name+": the Reformed total")
			if err != nil {
				return nil, err
			}
			totalCatholic, err := units(fields[at[4]], name+": the Catholic total")
			if err != nil {
				return nil, err
			}
			without, err := units(fields[at[5]], name+": the total without church")
			if err != nil {
				return nil, err
			}
			if pending != nil {
				return nil, fmt.Errorf("%s: a part without a municipality", name)
			}
			if state+municipality+reformed != totalReformed {
				return nil, fmt.Errorf("%s: state, municipality and Reformed parish are not the Reformed total", name)
			}
			if state+municipality+catholic != totalCatholic {
				return nil, fmt.Errorf("%s: state, municipality and Catholic parish are not the Catholic total", name)
			}
			if state+municipality != without {
				return nil, fmt.Errorf("%s: state and municipality are not the total without church", name)
			}
			n, err := named(places, "AR", name, nil)
			if err != nil {
				return nil, err
			}
			lines = append(lines, line{Number: n, Municipality: municipality, Reformed: reformed, Catholic: catholic})
			open = -1
		case 4:
			// A municipality whose Catholic parish is split: name, municipality, Reformed name and units, the
			// Reformed total and the total without church; the Catholic figure is the part above.
			name := strings.Join(fields[:at[0]], " ")
			municipality, err := units(fields[at[0]], name+": the municipality's")
			if err != nil {
				return nil, err
			}
			reformed, err := units(fields[at[1]], name+": the Reformed parish's")
			if err != nil {
				return nil, err
			}
			totalReformed, err := units(fields[at[2]], name+": the Reformed total")
			if err != nil {
				return nil, err
			}
			without, err := units(fields[at[3]], name+": the total without church")
			if err != nil {
				return nil, err
			}
			if pending == nil {
				return nil, fmt.Errorf("%s: no part above it", name)
			}
			if state+municipality+reformed != totalReformed {
				return nil, fmt.Errorf("%s: state, municipality and Reformed parish are not the Reformed total", name)
			}
			if state+municipality != without {
				return nil, fmt.Errorf("%s: state and municipality are not the total without church", name)
			}
			if state+municipality+pending.units != pending.total {
				return nil, fmt.Errorf("%s: state, municipality and %s are not its total", name, pending.name)
			}
			n, err := named(places, "AR", name, nil)
			if err != nil {
				return nil, err
			}
			lines = append(lines, line{Number: n, Municipality: municipality, Reformed: reformed,
				Catholic: pending.units})
			pending = nil
			open = len(lines) - 1
		case 2:
			// A Catholic parish's line of a split municipality: its name, units and total.
			name := strings.Join(fields[:at[0]], " ")
			part, err := units(fields[at[0]], name+": the Catholic parish's")
			if err != nil {
				return nil, err
			}
			total, err := units(fields[at[1]], name+": the Catholic total")
			if err != nil {
				return nil, err
			}
			if open >= 0 {
				municipality := lines[open].Municipality
				if state+municipality+part != total {
					return nil, fmt.Errorf("%s: state, municipality and parish are not its total", name)
				}
				if part != lines[open].Catholic {
					lines[open].Varies = true
				}
				open = -1
			} else {
				pending = &appenzellOuterPart{name: name, units: part, total: total}
			}
		}
	}
	if pending != nil {
		return nil, fmt.Errorf("%s: a part without a municipality", pending.name)
	}
	if open >= 0 {
		return nil, fmt.Errorf("municipality %d: no second part", lines[open].Number)
	}
	if cantonFigure != state {
		return nil, fmt.Errorf("the canton's multiplier is %d, want %d", cantonFigure, state)
	}
	return lines, complete(lines, places)
}
