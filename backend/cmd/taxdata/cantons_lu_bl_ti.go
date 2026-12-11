package main

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// named is the BFS number of a municipality a list names, by place; aliases holds the names a list writes otherwise
// than the directory, by place.
func named(places map[string]int, canton, name string, aliases map[string]string) (int, error) {
	key := place(name, canton)
	if alias, ok := aliases[key]; ok {
		key = place(alias, canton)
	}
	n, ok := places[key]
	if !ok {
		return 0, fmt.Errorf("%q is no municipality of the directory", name)
	}
	return n, nil
}

var (
	// lucerneLine is a municipality of Lucerne's list: its name, its units, the Catholic parish's (and that parish's
	// name where it is not the municipality's), the Reformed parish's and that parish's name, and the four totals with
	// the canton's units, which the first row has on the line above.
	lucerneLine = regexp.MustCompile(`^(\S.*?) {2,}(\d+\.\d+) +(\d+\.\d+) +(?:[^\d\s]\S* +)?(\d+\.\d+) +[^\d\s].*?(?: +(\d+\.\d+) +(\d+\.\d+) +(\d+\.\d+) +(\d+\.\d+))? *$`)
	// lucerneYear is the list's title: "Steuereinheiten 2026".
	lucerneYear = regexp.MustCompile(`Steuereinheiten\s+(\d{4})`)
	// lucerneCanton is the canton's units, which the totals include: "Staatssteuer: 1.45 Einheiten".
	lucerneCanton = regexp.MustCompile(`Staatssteuer:\s+(\d+\.\d+)\s+Einheiten`)
	// The Christ Catholic parish levies the same in the whole canton, said in the header of the totals.
	lucerneChristCatholic = regexp.MustCompile(`(\d+\.\d+)\s+chr\.\s*kath\.\s+Kirche`)
	// lucerneAliases is the names the list writes otherwise than the directory.
	lucerneAliases = map[string]string{"HERGISWIL": "Hergiswil bei Willisau"}
)

// Lucerne reads the text of Lucerne's list, in units: multiples of the tax per unit (1.85, 0.2565). Where the
// totals stand on a municipality's line, they have to be the sums of its figures.
func Lucerne(download []byte, year int, places map[string]int) ([]line, error) {
	if err := of(download, lucerneYear, year); err != nil {
		return nil, err
	}
	figure := func(re *regexp.Regexp, what string) (int64, error) {
		m := re.FindSubmatch(download)
		if m == nil {
			return 0, fmt.Errorf("no %s", what)
		}
		return hundredths(string(m[1]), 100)
	}
	canton, err := figure(lucerneCanton, "units of the canton")
	if err != nil {
		return nil, err
	}
	christCatholic, err := figure(lucerneChristCatholic, "Christ Catholic units in the header")
	if err != nil {
		return nil, err
	}
	var lines []line
	for text := range strings.SplitSeq(string(download), "\n") {
		m := lucerneLine.FindStringSubmatch(strings.TrimRight(text, "\r"))
		if m == nil {
			continue
		}
		n, err := named(places, "LU", m[1], lucerneAliases)
		if err != nil {
			return nil, err
		}
		l := line{Number: n, ChristCatholic: christCatholic}
		for i, into := range []*int64{&l.Municipality, &l.Catholic, &l.Reformed} {
			if *into, err = hundredths(m[2+i], 100); err != nil {
				return nil, fmt.Errorf("%s: %w", m[1], err)
			}
		}
		if m[5] != "" {
			for i, part := range []int64{l.Catholic, l.Reformed, l.ChristCatholic, 0} {
				total, err := hundredths(m[5+i], 100)
				if err != nil {
					return nil, fmt.Errorf("%s: %w", m[1], err)
				}
				if total != canton+l.Municipality+part {
					return nil, fmt.Errorf("%s: total %s is not the sum of its figures", m[1], m[5+i])
				}
			}
		}
		lines = append(lines, l)
	}
	return lines, complete(lines, places)
}

// baselLandAliases is the names Basel-Landschaft's list writes otherwise than the directory.
var baselLandAliases = map[string]string{"BURG I.L.": "Burg im Leimental"}

// BaselLand reads the table of Basel-Landschaft's export, in percent of the normal state tax: the municipality's
// multiplier for the year and the Roman Catholic parish's. The Reformed and the Christ Catholic parishes levy in
// percent of the taxable income: theirs is not taken (package tax: canton.unrecorded). Each header repeats per
// district; the column of the year is found under it.
func BaselLand(download []byte, year int, places map[string]int) ([]line, error) {
	rows := rowsOf(fromWindows1252(download))
	own, catholic := -1, -1
	var lines []line
	for i, row := range rows {
		if len(row) == 0 {
			continue
		}
		name := row[0]
		if name == "Gemeinde" && i+1 < len(rows) {
			own, catholic = -1, -1
			years := rows[i+1]
			// A heading spans fewer columns than the years under it: the empty cells after it are its own.
			heading := ""
			for c := 1; c < len(row) && c < len(years); c++ {
				if row[c] != "" {
					heading = row[c]
				}
				if years[c] != strconv.Itoa(year) {
					continue
				}
				switch {
				case strings.HasPrefix(heading, "Einkommen, Vermögen") && own < 0:
					own = c
				case strings.HasPrefix(heading, "Kirche") && catholic < 0:
					catholic = c
				}
			}
			if own < 0 || catholic < 0 {
				return nil, fmt.Errorf("no column for %d", year)
			}
			if i == 0 || len(rows[i-1]) <= catholic || !strings.HasPrefix(rows[i-1][catholic], "Röm.-kath.") {
				return nil, errors.New("the church column is not the Roman Catholic parish's")
			}
			continue
		}
		if own < 0 || name == "" || name == "Ganzer Kanton" || strings.HasPrefix(name, "Bez.") ||
			len(row) <= max(own, catholic) {
			continue
		}
		if _, err := hundredths(row[own], 1); err != nil {
			// A header or a note, not a municipality.
			continue
		}
		n, err := named(places, "BL", name, baselLandAliases)
		if err != nil {
			return nil, err
		}
		l := line{Number: n}
		if l.Municipality, err = hundredths(row[own], 1); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		if l.Catholic, err = hundredths(row[catholic], 1); err != nil {
			return nil, fmt.Errorf("%s: %w", name, err)
		}
		lines = append(lines, l)
	}
	if own < 0 {
		return nil, errors.New("no header row")
	}
	return lines, complete(lines, places)
}

// ticinoAliases is the names Ticino's list writes otherwise than the directory.
var ticinoAliases = map[string]string{"BOSCO GURIN": "Bosco/Gurin", "BRIONE S/MINUSIO": "Brione sopra Minusio"}

// Ticino reads the table of Ticino's page: one row per municipality by name, in capitals, a column per year with the
// multiplier for natural persons and the one for legal persons ("95/95"), in percent of the cantonal tax. The
// parishes' rates are not published: there is no church figure.
func Ticino(download []byte, year int, places map[string]int) ([]line, error) {
	rows := rowsOf(string(download))
	value := -1
	var lines []line
	for _, row := range rows {
		if len(row) == 0 {
			continue
		}
		if strings.HasPrefix(row[0], "Moltiplicatori") {
			for c, h := range row {
				if h == strconv.Itoa(year) {
					value = c
				}
			}
			if value < 0 {
				return nil, fmt.Errorf("no column for %d", year)
			}
			continue
		}
		if value < 0 || len(row) <= value {
			continue
		}
		n, err := named(places, "TI", row[0], ticinoAliases)
		if err != nil {
			return nil, err
		}
		natural, _, ok := strings.Cut(row[value], "/")
		if !ok {
			return nil, fmt.Errorf("%s: %q is not two multipliers", row[0], row[value])
		}
		l := line{Number: n}
		if l.Municipality, err = hundredths(strings.TrimSpace(natural), 1); err != nil {
			return nil, fmt.Errorf("%s: %w", row[0], err)
		}
		lines = append(lines, l)
	}
	if value < 0 {
		return nil, errors.New("no header row")
	}
	return lines, complete(lines, places)
}
