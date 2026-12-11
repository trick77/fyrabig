package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// juraYear is the page's heading: "QUOTITES D'IMPOT DES COMMUNES ET TAUX IMPOTS 2026".
var juraYear = regexp.MustCompile(`QUOTITES\s+D'IMPOT\s+DES\s+COMMUNES\s+ET\s+TAUX\s+IMPOTS\s+(\d{4})`)

// juraState is the state's quotité for the year, as the page heads it (three times, once per district); the tax code
// holds it too. Service des contributions, "Quotités d'impôt des communes et taux impôts 2026".
var juraState = map[int]string{2026: "2,85"}

// juraAliases is the names the list writes otherwise than the directory, by place: "Le Genevez" for Les Genevez and
// the abbreviation "St-Brais" for Saint-Brais.
var juraAliases = map[string]string{
	"GENEVEZ":  "Les Genevez",
	"ST-BRAIS": "Saint-Brais",
}

// juraRow is one row of a commune: the name as the list writes it and the two church rates in hundredths of a percent.
type juraRow struct {
	name               string
	bare               bool
	catholic, reformed int64
}

// juraCommune collects the rows of one commune.
type juraCommune struct {
	number  int
	quotity int64
	rows    []juraRow
}

// Jura reads the list "Quotités d'impôt des communes et taux impôts" of the Jura tax administration, as
// "pdftotext -layout" writes it: one row per commune or former commune with its quotité in units and the church rates
// in percent of the state's tax. A merged commune has a row per part, named "<commune> (<part>)", and its bare name
// where the list gives one; a name may wrap over three lines.
func Jura(download []byte, year int, places map[string]int) ([]line, error) {
	if err := of(download, juraYear, year); err != nil {
		return nil, err
	}
	state, ok := juraState[year]
	if !ok {
		return nil, fmt.Errorf("no state quotity for %d", year)
	}
	page := string(download)
	heading, value := false, false
	for text := range strings.SplitSeq(page, "\n") {
		if strings.Contains(text, "l'Etat:") {
			heading = true
		}
		if fields := strings.Fields(text); len(fields) > 0 && fields[0] == state {
			value = true
		}
	}
	if !heading || !value {
		return nil, fmt.Errorf("no state quotity %s", state)
	}
	communes := map[string]*juraCommune{}
	var order []string
	previous := ""
	for text := range strings.SplitSeq(page, "\n") {
		trimmed := strings.TrimSpace(strings.TrimRight(text, "\r"))
		if trimmed == "" {
			continue
		}
		fields := strings.Fields(trimmed)
		n, err := strconv.Atoi(fields[0])
		if err != nil || n < 100 || n > 999 || len(fields) < 8 {
			previous = trimmed
			continue
		}
		at := len(fields) - 7
		quotity, err := hundredths(fields[at], 100)
		if err != nil {
			return nil, fmt.Errorf("%s: the quotity: %w", trimmed, err)
		}
		catholic, err := hundredths(fields[at+2], 1)
		if err != nil {
			return nil, fmt.Errorf("%s: the Catholic rate: %w", trimmed, err)
		}
		reformed, err := hundredths(fields[at+3], 1)
		if err != nil {
			return nil, fmt.Errorf("%s: the Reformed rate: %w", trimmed, err)
		}
		// A numbered line without a name is the figures of the commune named on the line above.
		name := strings.Join(fields[1:at], " ")
		if name == "" {
			name = previous
		}
		commune := name
		if i := strings.Index(commune, " ("); i >= 0 {
			commune = commune[:i]
		}
		c, ok := communes[commune]
		if !ok {
			number, err := named(places, "JU", commune, juraAliases)
			if err != nil {
				return nil, err
			}
			c = &juraCommune{number: number, quotity: quotity}
			communes[commune] = c
			order = append(order, commune)
		}
		if c.quotity != quotity {
			return nil, fmt.Errorf("%s: %d is not the %d of another row", commune, quotity, c.quotity)
		}
		c.rows = append(c.rows, juraRow{name: name, bare: name == commune, catholic: catholic, reformed: reformed})
		previous = trimmed
	}
	var lines []line
	for _, name := range order {
		c := communes[name]
		chosen := c.rows[0]
		for _, r := range c.rows {
			if r.bare {
				chosen = r
			}
		}
		l := line{Number: c.number, Municipality: c.quotity, Reformed: chosen.reformed, Catholic: chosen.catholic}
		for _, r := range c.rows {
			if r.catholic != chosen.catholic || r.reformed != chosen.reformed {
				l.Varies = true
			}
		}
		lines = append(lines, l)
	}
	return lines, complete(lines, places)
}
