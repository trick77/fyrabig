package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// solothurnDecided is the figure the government set where the list marks a row "**": Dornach's 2026 multiplier, which
// the municipality had not budgeted when the list was made. Regierungsrat, RRB Nr. 2026/1230 of 30 June 2026: "Der
// Steuerfuss: Natürliche Personen 92 % der einfachen Staatssteuer".
var solothurnDecided = map[int]map[string]int64{2026: {"Dornach": 92_00}}

// solothurnYears are the editions the list is read for: 2026, the one its title and table headers show.
var solothurnYears = map[int]bool{2026: true}

// solothurnAliases is the names the list writes otherwise than the directory, by place.
var solothurnAliases = map[string]string{
	"ERLINSBACH SO":       "Erlinsbach (SO)",
	"NUGLAR-ST.PANTALEON": "Nuglar-St. Pantaleon",
	"WANGEN":              "Wangen bei Olten",
}

// solothurnEntry is one row of the natural persons' table.
type solothurnEntry struct {
	name         string
	municipality int64
}

// solothurnRates is one row's church figures, in hundredths of a percent.
type solothurnRates struct {
	catholic, reformed, christ          int64
	hasCatholic, hasReformed, hasChrist bool
}

// solothurnChurch is one municipality's church figures and those of its parts.
type solothurnChurch struct {
	name   string
	rates  solothurnRates
	parts  []solothurnRates
	varies bool
}

// Solothurn reads the "Statistische Mitteilung Steuern und Gebühren" of the Solothurn office for communes: table 2.1.1
// with the municipalities' natural persons' multipliers (two blocks side by side, names wrapped over lines), and table
// 4.4 with the church multipliers, whose columns the page's header line fixes. Halten and Oekingen, merged into
// Kriegstetten on 1 January 2026, are left out; Dornach's "**" row takes the figure the government set.
func Solothurn(download []byte, year int, places map[string]int) ([]line, error) {
	if !solothurnYears[year] {
		return nil, fmt.Errorf("no figures for %d", year)
	}
	lines := strings.Split(string(download), "\n")
	start, end := section(lines, "2.1.1", "Tabelle: Steuerfüsse natürliche Personen", "2.2", "Juristische Personen")
	if start < 0 || end < start {
		return nil, fmt.Errorf("no table 2.1.1")
	}
	municipalities, err := solothurnMunicipalities(lines[start:end], year)
	if err != nil {
		return nil, err
	}
	start, end = section(lines, "4.4", "Tabelle: Steuerbezug der Kirchgemeinden", "4.5", "Zuordnung der Einwohnergemeinden")
	if start < 0 || end < start {
		return nil, fmt.Errorf("no table 4.4")
	}
	churches, err := solothurnChurches(lines[start:end])
	if err != nil {
		return nil, err
	}
	var out []line
	for _, e := range municipalities {
		c, ok := churches[soCanonical(e.name)]
		if !ok {
			return nil, fmt.Errorf("%s: no row in table 4.4", e.name)
		}
		n, err := named(places, "SO", e.name, solothurnAliases)
		if err != nil {
			return nil, err
		}
		out = append(out, line{Number: n, Municipality: e.municipality, Reformed: c.rates.reformed,
			Catholic: c.rates.catholic, ChristCatholic: c.rates.christ, Varies: c.varies})
	}
	return out, complete(out, places)
}

// section finds the lines from the one that starts with number and holds what, to the one that starts with end.
func section(lines []string, number, what, end, endWhat string) (int, int) {
	start := -1
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, number) && strings.Contains(t, what) && !strings.Contains(t, "....") {
			start = i + 1
			break
		}
	}
	if start < 0 {
		return -1, -1
	}
	for i := start; i < len(lines); i++ {
		t := strings.TrimSpace(lines[i])
		if strings.HasPrefix(t, end) && strings.Contains(t, endWhat) {
			return start, i
		}
	}
	return start, len(lines)
}

// solothurnMunicipalities reads table 2.1.1: two blocks per line, split at the second "Gemeinde" of the page's header.
func solothurnMunicipalities(lines []string, year int) ([]solothurnEntry, error) {
	var out []solothurnEntry
	right := -1
	var leftPending, rightPending string
	var leftLast, rightLast int
	parse := func(text string, pending *string, last *int) error {
		trimmed := strings.TrimSpace(text)
		if trimmed == "" {
			return nil
		}
		fields := strings.Fields(trimmed)
		first := -1
		for i, f := range fields {
			if _, err := strconv.ParseFloat(strings.ReplaceAll(f, ",", "."), 64); err == nil {
				first = i
				break
			}
		}
		if first < 0 {
			if *last >= 0 && strings.HasSuffix(out[*last].name, "-") {
				out[*last].name += trimmed
				return nil
			}
			if *pending != "" {
				*pending += " "
			}
			*pending += trimmed
			return nil
		}
		name := strings.Join(fields[:first], " ")
		if *pending != "" {
			if name == "" {
				name = *pending
			} else {
				name = *pending + " " + name
			}
		}
		*pending = ""
		if strings.HasPrefix(name, "Bezirk") {
			return nil
		}
		name = soCleanName(name)
		if name == "Halten" || name == "Oekingen" {
			return nil
		}
		if first+1 >= len(fields) {
			return fmt.Errorf("%s: no 2026 multiplier", name)
		}
		value := fields[first+1]
		var municipality int64
		if strings.Contains(value, "**") {
			decided, ok := solothurnDecided[year][name]
			if !ok {
				return fmt.Errorf("%s: a \"**\" row without a decided figure", name)
			}
			municipality = decided
		} else {
			var err error
			if municipality, err = hundredths(value, 1); err != nil {
				return fmt.Errorf("%s: the multiplier: %w", name, err)
			}
		}
		out = append(out, solothurnEntry{name: name, municipality: municipality})
		*last = len(out) - 1
		return nil
	}
	for _, l := range lines {
		line := strings.TrimRight(l, "\r")
		t := strings.TrimSpace(line)
		if strings.Contains(t, "Gemeinde") && strings.Contains(t, "2025") && strings.Contains(t, "2026") {
			first := strings.Index(line, "Gemeinde")
			second := strings.Index(line[first+1:], "Gemeinde")
			if second >= 0 {
				right = first + 1 + second
			} else {
				right = len(line)
			}
			leftPending, rightPending = "", ""
			leftLast, rightLast = -1, -1
			continue
		}
		if strings.Contains(t, "%") || strings.Contains(t, "Ver-") || strings.Contains(t, "änd.") ||
			strings.Contains(t, "/ 57") || strings.HasPrefix(t, "*Fusion") || strings.HasPrefix(t, "Tabelle") {
			continue
		}
		leftPart, rightPart := line, ""
		if right > 0 && right < len(line) {
			leftPart, rightPart = line[:right], line[right:]
		}
		if err := parse(leftPart, &leftPending, &leftLast); err != nil {
			return nil, err
		}
		if err := parse(rightPart, &rightPending, &rightLast); err != nil {
			return nil, err
		}
	}
	return out, nil
}

// solothurnChurches reads table 4.4, whose figures are placed under the year columns of each page's header.
func solothurnChurches(lines []string) (map[string]*solothurnChurch, error) {
	var cols []int
	var current, last *solothurnChurch
	var pending string
	var pendingPart, districtSuffix bool
	out := map[string]*solothurnChurch{}
	finish := func() {
		if current == nil {
			return
		}
		if !current.rates.hasCatholic {
			for _, p := range current.parts {
				if p.hasCatholic {
					current.rates.catholic, current.rates.hasCatholic = p.catholic, true
					break
				}
			}
		}
		if !current.rates.hasReformed {
			for _, p := range current.parts {
				if p.hasReformed {
					current.rates.reformed, current.rates.hasReformed = p.reformed, true
					break
				}
			}
		}
		if !current.rates.hasChrist {
			for _, p := range current.parts {
				if p.hasChrist {
					current.rates.christ, current.rates.hasChrist = p.christ, true
					break
				}
			}
		}
		for _, p := range current.parts {
			if p.hasCatholic && p.catholic != current.rates.catholic ||
				p.hasReformed && p.reformed != current.rates.reformed ||
				p.hasChrist && p.christ != current.rates.christ {
				current.varies = true
			}
		}
		out[soCanonical(current.name)] = current
		current = nil
	}
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if strings.Contains(t, "Bezirk") && strings.Contains(t, "2025") && strings.Contains(t, "2026") {
			cols = nil
			for _, m := range regexp.MustCompile(`2025|2026`).FindAllStringIndex(t, -1) {
				cols = append(cols, m[0])
			}
			if len(cols) != 4 && len(cols) != 6 {
				return nil, fmt.Errorf("the church table's header has %d year columns, want 4 or 6", len(cols))
			}
			pending, pendingPart, districtSuffix = "", false, false
			last = nil
			continue
		}
		if t == "" || strings.Contains(t, "/ 57") || strings.Contains(t, "Gemeinde") ||
			strings.Contains(t, "Römisch-katholisch") || strings.Contains(t, "Evangelisch-") ||
			strings.Contains(t, "reformiert") || strings.Contains(t, "Christkatholisch") ||
			strings.Contains(t, "Ver-") || strings.Contains(t, "ände-") || strings.Contains(t, "rung") ||
			t == "Kein Bezug" || strings.HasPrefix(t, "Quelle") || strings.HasPrefix(t, "Tabelle 11") {
			continue
		}
		if len(cols) == 0 {
			continue
		}
		indent := len(l) - len(strings.TrimLeft(l, " "))
		first := cols[0]
		namePart := ""
		if first < len(l) {
			namePart = strings.TrimSpace(l[:first])
		}
		type token struct {
			value string
			at    int
		}
		var tokens []token
		offset := 0
		for _, f := range strings.Fields(l) {
			at := strings.Index(l[offset:], f)
			if at < 0 {
				continue
			}
			at += offset
			offset = at + len(f)
			if _, err := strconv.ParseFloat(strings.ReplaceAll(f, ",", "."), 64); err == nil {
				tokens = append(tokens, token{f, at})
			}
		}
		if len(tokens) == 0 {
			// A name fragment, or the suffix of one wrapped over the figures.
			if districtSuffix {
				districtSuffix = false
				continue
			}
			if last != nil && (strings.HasSuffix(last.name, "-") || last.name == "Bezirk") {
				if last.name != "Bezirk" {
					last.name += t
				}
				continue
			}
			if strings.Contains(t, "(Ortsteil)") {
				continue
			}
			if pending != "" {
				pending += " "
			}
			pending += t
			pendingPart = indent >= 4
			continue
		}
		name := strings.TrimSpace(namePart)
		if pending != "" {
			if name == "" {
				name = pending
			} else {
				name = pending + " " + name
			}
		}
		part := pendingPart || strings.Contains(name, "(Ortsteil)")
		pending, pendingPart = "", false
		if name == "" {
			continue
		}
		footnote := false
		name, footnote = soFootnote(name)
		if name == "Halten" || name == "Oekingen" {
			continue
		}
		if strings.HasPrefix(name, "Bezirk") {
			districtSuffix = name == "Bezirk"
			finish()
			last = nil
			continue
		}
		var rates solothurnRates
		for _, tk := range tokens {
			nearest, dist := 0, 1<<30
			for i, c := range cols {
				d := tk.at - c
				if d < 0 {
					d = -d
				}
				if d < dist {
					nearest, dist = i, d
				}
			}
			if dist > 12 || nearest%2 == 0 {
				continue
			}
			v, err := hundredths(tk.value, 1)
			if err != nil {
				return nil, fmt.Errorf("%s: %w", name, err)
			}
			switch nearest / 2 {
			case 0:
				rates.catholic, rates.hasCatholic = v, true
			case 1:
				rates.reformed, rates.hasReformed = v, true
			case 2:
				rates.christ, rates.hasChrist = v, true
			}
		}
		if part {
			if current == nil {
				return nil, fmt.Errorf("%s: an Ortsteil before any municipality", name)
			}
			current.parts = append(current.parts, rates)
			last = nil
			continue
		}
		finish()
		name = strings.TrimSpace(strings.TrimSuffix(name, "*"))
		current = &solothurnChurch{name: name, rates: rates, varies: footnote}
		last = current
	}
	finish()
	return out, nil
}

// soFootnote strips a footnote mark 1) to 5) from a municipality's name and says whether it carried one.
func soFootnote(name string) (string, bool) {
	for i := 1; i <= 5; i++ {
		mark := fmt.Sprintf("%d)", i)
		if strings.HasSuffix(name, mark) {
			return strings.TrimSpace(strings.TrimSuffix(name, mark)), true
		}
	}
	return name, false
}

// soCleanName strips the footnote and the footnote star from a name of table 2.1.1.
func soCleanName(name string) string {
	name, _ = soFootnote(name)
	return strings.TrimSpace(strings.TrimSuffix(name, "*"))
}

// soCanonical is a name of either table as the directory knows it.
func soCanonical(name string) string {
	name, _ = soFootnote(name)
	name = strings.TrimSpace(strings.TrimSuffix(name, "*"))
	key := place(name, "SO")
	if alias, ok := solothurnAliases[key]; ok {
		key = place(alias, "SO")
	}
	return key
}
