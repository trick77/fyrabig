package main

import (
	"fmt"
	"strconv"
	"strings"
)

// obwaldenState is the canton's multiplier in hundredths of a percent of the simple tax, by tax year: 3.15 units under
// StG (GDB 641.4) Art. 2 and 0.10 units for the flood protection of the Sarneraa valley under the Gesetz über das
// Projekt Hochwassersicherheit Sarneraatal (GDB 740.2) Art. 8, together 3.25 units for 2026. The tax code holds the
// figure, so the list is refused when a row says otherwise.
var obwaldenState = map[int]int64{2026: 325_00}

// obwaldenFootnotes are the superscript digits the list glues to a cell whose sum it explains in a footnote.
var obwaldenFootnotes = strings.NewReplacer(
	"⁰", "", "¹", "", "²", "", "³", "", "⁴", "",
	"⁵", "", "⁶", "", "⁷", "", "⁸", "", "⁹", "",
)

// obwaldenSum reads a cell of the list as a sum of units, in hundredths of a percent: "3.76 + 0.10" is 386. An empty
// cell is 0.
func obwaldenSum(cell string) (int64, error) {
	var total, sign int64 = 0, 1
	for _, term := range strings.Fields(obwaldenFootnotes.Replace(cell)) {
		switch term {
		case "+":
			sign = 1
			continue
		case "-":
			sign = -1
			continue
		}
		v, err := hundredths(term, 100)
		if err != nil {
			return 0, fmt.Errorf("%q: %w", term, err)
		}
		total += sign * v
		sign = 1
	}
	return total, nil
}

// Obwalden reads the page "Steuerfüsse …" of the Obwalden tax administration: one table per tax period, headed by
// "Steuerperiode <year>", with a row per municipality. The cells are sums of units with a footnote mark where the list
// explains a surcharge or a rebate; the totals add the state's, the municipality's and the parish's. Obwalden has no
// Christ Catholic church.
func Obwalden(download []byte, year int, places map[string]int) ([]line, error) {
	want, ok := obwaldenState[year]
	if !ok {
		return nil, fmt.Errorf("no state multiplier for %d", year)
	}
	marker := "Steuerperiode " + strconv.Itoa(year)
	page := string(download)
	start := strings.Index(page, marker)
	if start < 0 {
		return nil, fmt.Errorf("no table for %d", year)
	}
	section := page[start+len(marker):]
	if next := strings.Index(section, "Steuerperiode "); next >= 0 {
		section = section[:next]
	}
	rows := rowsOf(section)
	if len(rows) < 2 {
		return nil, fmt.Errorf("no row for %d", year)
	}
	var lines []line
	for _, row := range rows[1:] {
		if len(row) < 7 {
			return nil, fmt.Errorf("%q: %d cells, want 7", row[0], len(row))
		}
		state, err := obwaldenSum(row[1])
		if err != nil {
			return nil, fmt.Errorf("%s: the state's: %w", row[0], err)
		}
		if state != want {
			return nil, fmt.Errorf("%s: the state's multiplier is %d, want %d", row[0], state, want)
		}
		municipality, err := obwaldenSum(row[2])
		if err != nil {
			return nil, fmt.Errorf("%s: the municipality's: %w", row[0], err)
		}
		catholic, err := obwaldenSum(row[3])
		if err != nil {
			return nil, fmt.Errorf("%s: the Catholic parish's: %w", row[0], err)
		}
		reformed, err := obwaldenSum(row[4])
		if err != nil {
			return nil, fmt.Errorf("%s: the Reformed parish's: %w", row[0], err)
		}
		totalCatholic, err := obwaldenSum(row[5])
		if err != nil {
			return nil, fmt.Errorf("%s: the Catholic total: %w", row[0], err)
		}
		totalReformed, err := obwaldenSum(row[6])
		if err != nil {
			return nil, fmt.Errorf("%s: the Reformed total: %w", row[0], err)
		}
		if state+municipality+catholic != totalCatholic {
			return nil, fmt.Errorf("%s: state, municipality and Catholic parish are not the Catholic total", row[0])
		}
		if state+municipality+reformed != totalReformed {
			return nil, fmt.Errorf("%s: state, municipality and Reformed parish are not the Reformed total", row[0])
		}
		n, err := named(places, "OW", row[0], nil)
		if err != nil {
			return nil, err
		}
		lines = append(lines, line{Number: n, Municipality: municipality, Reformed: reformed, Catholic: catholic})
	}
	return lines, complete(lines, places)
}
