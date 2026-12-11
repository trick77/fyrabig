package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
)

// BaselCity reads the table of the Basel-Stadt tax administration's "Verzeichnis der Ansätze, Devisenkurse, Abzüge und
// Freibeträge für die Steuern von natürlichen Personen" (Merkblatt 18000), as "pdftotext -layout" writes it: the first
// table has one column per tax period, and the income tax's cantonal multiplier, the canton's share (Kantonsanteil)
// and the municipalities' multipliers in percent. Values the sheet marks as provisional in italics do not say so in
// the text. The city of Basel levies no municipal tax (StG § 2 para. 3), so it gets no multiplier; Riehen's 40 percent
// for 2026 is also in its Steuerordnung (RiE 640.100).
func BaselCity(download []byte, year int, places map[string]int) ([]line, error) {
	const (
		cantonLabel  = "Kantonaler Steuerfuss für Einkommenssteuer"
		shareLabel   = "Steuerschlüssel für Einkommenssteuer (Kantonsanteil)"
		communeLabel = "Steuerfuss für Einkommenssteuer Einwohnergemeinde "
	)
	// The header names the periods after "Wert"; the same position after "Prozent" holds this year's value.
	column := -1
	for text := range strings.SplitSeq(string(download), "\n") {
		trimmed := strings.TrimSpace(text)
		if !strings.HasPrefix(trimmed, "Steuerfaktoren") {
			continue
		}
		fields := strings.Fields(trimmed)
		wert := slices.Index(fields, "Wert")
		if wert < 0 {
			break
		}
		for i, f := range fields[wert+1:] {
			if f == strconv.Itoa(year) {
				column = i
			}
		}
		break
	}
	if column < 0 {
		return nil, fmt.Errorf("no column for %d", year)
	}
	starts := func(trimmed, label string) bool {
		if !strings.HasPrefix(trimmed, label) {
			return false
		}
		rest := trimmed[len(label):]
		return rest != "" && (rest[0] == ' ' || rest[0] == '\t')
	}
	value := func(fields []string, what string) (int64, error) {
		at := slices.Index(fields, "Prozent")
		if at < 0 || at+1+column >= len(fields) {
			return 0, fmt.Errorf("%s: no value for %d", what, year)
		}
		v, err := hundredths(fields[at+1+column], 1)
		if err != nil {
			return 0, fmt.Errorf("%s: %w", what, err)
		}
		return v, nil
	}
	var cantonTax, share int64
	var haveCanton, haveShare bool
	var lines []line
	seen := map[string]bool{}
	for text := range strings.SplitSeq(string(download), "\n") {
		trimmed := strings.TrimSpace(text)
		fields := strings.Fields(trimmed)
		switch {
		case !haveCanton && starts(trimmed, cantonLabel):
			v, err := value(fields, cantonLabel)
			if err != nil {
				return nil, err
			}
			cantonTax, haveCanton = v, true
		case !haveShare && starts(trimmed, shareLabel):
			v, err := value(fields, shareLabel)
			if err != nil {
				return nil, err
			}
			share, haveShare = v, true
		case strings.HasPrefix(trimmed, communeLabel):
			at := slices.Index(fields, "Prozent")
			if at < 5 {
				continue
			}
			name := strings.Join(fields[4:at], " ")
			if seen[name] {
				continue
			}
			seen[name] = true
			v, err := value(fields, name)
			if err != nil {
				return nil, err
			}
			number, err := named(places, "BS", name, nil)
			if err != nil {
				return nil, err
			}
			lines = append(lines, line{Number: number, Municipality: v})
		}
	}
	if !haveCanton {
		return nil, fmt.Errorf("no %s", cantonLabel)
	}
	if cantonTax != 100_00 {
		return nil, fmt.Errorf("the cantonal multiplier is %.2f percent, want 100.00: the tax code relies on it",
			float64(cantonTax)/100)
	}
	if !haveShare {
		return nil, fmt.Errorf("no %s", shareLabel)
	}
	if share != 50_00 {
		return nil, fmt.Errorf("the canton's share is %.2f percent, want 50.00: the tax code relies on it",
			float64(share)/100)
	}
	// The city of Basel levies no municipal tax (StG § 2 para. 3).
	number, err := named(places, "BS", "Basel", nil)
	if err != nil {
		return nil, err
	}
	lines = append(lines, line{Number: number})
	return lines, complete(lines, places)
}
