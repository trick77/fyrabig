package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// grisonsYear is the list's first line: "Gemeindesteuerfüsse 2026 …".
var grisonsYear = regexp.MustCompile(`Gemeindesteuerfüsse\s+(\d{4})`)

// grisonsCanton is the canton's multiplier in hundredths of a percent of the simple tax, as the first line gives it:
// 92 percent for 2026. Grosser Rat, decisions on the budget 2026.
var grisonsCanton = map[int]int64{2026: 92_00}

// grisonsAliases is the names the list writes otherwise than the directory, by place. Each is the main row of a
// municipality, named after a part or in an abbreviated form; Safien/Tenna/Versam names the three communes whose
// merged municipality is Safiental.
var grisonsAliases = map[string]string{
	"CALANCA/ARVIGO":               "Calanca",
	"CELERINA":                     "Celerina/Schlarigna",
	"CONTERS I.P.":                 "Conters im Prättigau",
	"DAVOS PLATZ/DISCHMA/CLAVADEL": "Davos",
	"ILANZ":                        "Ilanz/Glion",
	"LANDQUART/IGIS":               "Landquart",
	"LUMNEZIA/CAMUNS/PEIDEN/SURCASTI/TERSNAUS/U": "Lumnezia",
	"MEDEL/LUCMAGN":          "Medel (Lucmagn)",
	"SAFIEN/TENNA/VERSAM":    "Safiental",
	"SEEWIS I. P.":           "Seewis im Prättigau",
	"SILS I.D.":              "Sils im Domleschg",
	"SILS I.E.":              "Sils im Engadin/Segl",
	"STA. MARIA I.C.":        "Santa Maria in Calanca",
	"TUJETSCH/SEDRUN":        "Tujetsch",
	"VALSOT/RAMOSCH/TSCHLIN": "Valsot",
	"ZILLIS":                 "Zillis-Reischen",
}

// Grisons reads the list "Gemeindesteuerfüsse …" of the Grisons tax administration, as "pdftotext -layout" writes it:
// a main row per municipality with its number, name, the municipal and the church multipliers, followed by rows for
// its fractions and parishes, indented and without a number. A Reformed member pays the parish's and the cantonal
// church's rate; the two are added. The list repeats its header on every page.
func Grisons(download []byte, year int, places map[string]int) ([]line, error) {
	if err := of(download, grisonsYear, year); err != nil {
		return nil, err
	}
	want, ok := grisonsCanton[year]
	if !ok {
		return nil, fmt.Errorf("no canton multiplier for %d", year)
	}
	page := string(download)
	canton := regexp.MustCompile(`Kantonssteuerfuss\s+(\d+)\s*%`).FindStringSubmatch(page)
	if canton == nil {
		return nil, fmt.Errorf("no canton multiplier")
	}
	if got, err := hundredths(canton[1], 1); err != nil {
		return nil, fmt.Errorf("the canton's multiplier: %w", err)
	} else if got != want {
		return nil, fmt.Errorf("the canton's multiplier is %d, want %d", got, want)
	}
	number := func(v string) bool {
		_, err := strconv.ParseFloat(strings.ReplaceAll(v, ",", "."), 64)
		return err == nil
	}
	digits := func(v string) bool {
		if v == "" {
			return false
		}
		for _, r := range v {
			if r < '0' || r > '9' {
				return false
			}
		}
		return true
	}
	var lines []line
	var current *line
	close := func() {
		if current != nil {
			lines = append(lines, *current)
			current = nil
		}
	}
	for text := range strings.SplitSeq(page, "\n") {
		trimmed := strings.TrimSpace(strings.TrimRight(text, "\r"))
		if trimmed == "" {
			continue
		}
		fields := strings.Fields(trimmed)
		// A main row starts with the postcode and the list's own number.
		if len(fields) >= 6 && len(fields[0]) == 4 && digits(fields[0]) && len(fields[1]) == 3 && digits(fields[1]) {
			at := -1
			for i := 2; i < len(fields); i++ {
				if number(fields[i]) {
					at = i
					break
				}
			}
			if at < 0 || at+3 >= len(fields) {
				continue
			}
			close()
			name := strings.Join(fields[2:at], " ")
			municipality, err := hundredths(fields[at], 1)
			if err != nil {
				return nil, fmt.Errorf("%s: the municipality's multiplier: %w", name, err)
			}
			reformed, err := hundredths(fields[at+1], 1)
			if err != nil {
				return nil, fmt.Errorf("%s: the Reformed parish's: %w", name, err)
			}
			cantonal, err := hundredths(fields[at+2], 1)
			if err != nil {
				return nil, fmt.Errorf("%s: the cantonal church's: %w", name, err)
			}
			catholic, err := hundredths(fields[at+3], 1)
			if err != nil {
				return nil, fmt.Errorf("%s: the Catholic parish's: %w", name, err)
			}
			n, err := named(places, "GR", name, grisonsAliases)
			if err != nil {
				return nil, err
			}
			current = &line{Number: n, Municipality: municipality, Reformed: reformed + cantonal, Catholic: catholic}
			continue
		}
		// A fraction row has a name and at least the four figures, while a municipality is open.
		if current == nil {
			continue
		}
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
		if first <= 0 || len(figures) < 4 {
			continue
		}
		municipality, err := hundredths(figures[0], 1)
		if err != nil {
			return nil, fmt.Errorf("%s: the fraction's multiplier: %w", fields[0], err)
		}
		if municipality != current.Municipality {
			return nil, fmt.Errorf("%s: %d is not the %d of its municipality", fields[0], municipality,
				current.Municipality)
		}
		reformed, err := hundredths(figures[1], 1)
		if err != nil {
			return nil, fmt.Errorf("%s: the Reformed parish's: %w", fields[0], err)
		}
		cantonal, err := hundredths(figures[2], 1)
		if err != nil {
			return nil, fmt.Errorf("%s: the cantonal church's: %w", fields[0], err)
		}
		catholic, err := hundredths(figures[3], 1)
		if err != nil {
			return nil, fmt.Errorf("%s: the Catholic parish's: %w", fields[0], err)
		}
		if reformed+cantonal != current.Reformed || catholic != current.Catholic {
			current.Varies = true
		}
	}
	close()
	return lines, complete(lines, places)
}
