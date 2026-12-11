package main

import (
	"fmt"
	"regexp"
	"strconv"
	"strings"
)

// glarusYear is the list's title: "Gemeinde- und Kirchensteuer 2026".
var glarusYear = regexp.MustCompile(`Gemeinde-\s+und\s+Kirchensteuer\s+(\d{4})`)

// glarusCanton is the canton's multiplier and its building tax surcharge, in percent of the simple tax, as the
// Landsgemeinde sets them: 58 and 1.7 for 2026 (Landsgemeinde of 4 May 2025). The list repeats them as
// "Kantonssteuer 58%" and "Bausteuer Kanton 1.7%".
var glarusCanton = map[int][2]string{2026: {"58", "1.7"}}

// glarusVillage is one village's figures in a municipality's block: the Reformed and the Catholic parish's
// multiplier for natural persons, in hundredths of a percent.
type glarusVillage struct {
	name               string
	reformed, catholic int64
}

// glarusBlock is one municipality's block: its villages and the sum they have to share.
type glarusBlock struct {
	number       int
	municipality int64
	name         string
	withBuilding bool
	villages     []glarusVillage
}

// Glarus reads the "Gemeinde- und Kirchensteuer" list of the Glarus tax administration, as "pdftotext -layout" writes
// it: one block per municipality, headed by its name ("ohne Bausteuer" where the municipality levies none), and one
// row per village with the Gemeindesteuer, the Bausteuer where it is levied, and the Reformed and the Catholic
// parish's percentages for natural persons. The municipality's multiplier is the Gemeindesteuer plus the Bausteuer,
// which every village of the block has to share. Its parishes' figures are those of the village named like the
// municipality, or the block's first; they vary when a village gives another. Glarus has no Christ Catholic church.
func Glarus(download []byte, year int, places map[string]int) ([]line, error) {
	if err := of(download, glarusYear, year); err != nil {
		return nil, err
	}
	figures, ok := glarusCanton[year]
	if !ok {
		return nil, fmt.Errorf("no canton figures for %d", year)
	}
	var (
		lines        []line
		current      *glarusBlock
		cantonFigure string
		building     string
	)
	finalize := func() error {
		if current == nil {
			return nil
		}
		if len(current.villages) == 0 {
			return fmt.Errorf("%s: no village", current.name)
		}
		chosen := current.villages[0]
		for _, v := range current.villages {
			if place(v.name, "GL") == place(current.name, "GL") {
				chosen = v
			}
		}
		l := line{Number: current.number, Municipality: current.municipality, Reformed: chosen.reformed,
			Catholic: chosen.catholic}
		for _, v := range current.villages {
			if v.reformed != chosen.reformed || v.catholic != chosen.catholic {
				l.Varies = true
			}
		}
		lines = append(lines, l)
		current = nil
		return nil
	}
	number := func(trimmed string) bool {
		_, err := strconv.ParseFloat(strings.ReplaceAll(trimmed, ",", "."), 64)
		return err == nil
	}
	legend := func(trimmed string) bool {
		return strings.Contains(trimmed, "%") || strings.HasPrefix(trimmed, "Gemeinde ") ||
			strings.HasPrefix(trimmed, "Gemeindesteuer") || strings.HasPrefix(trimmed, "Bausteuer ") ||
			strings.HasPrefix(trimmed, "NP ") || strings.HasPrefix(trimmed, "JP ") || strings.HasPrefix(trimmed, "www.")
	}
	for text := range strings.SplitSeq(string(download), "\n") {
		trimmed := strings.TrimSpace(strings.TrimRight(text, "\r"))
		if trimmed == "" {
			continue
		}
		fields := strings.Fields(trimmed)
		switch {
		case (len(fields) == 6 || len(fields) == 7) && number(fields[1]):
			if current == nil {
				return nil, fmt.Errorf("%s: a village before any municipality", fields[0])
			}
			var sum int64
			if current.withBuilding {
				community, err := hundredths(fields[1], 1)
				if err != nil {
					return nil, fmt.Errorf("%s: the Gemeindesteuer: %w", fields[0], err)
				}
				withBuilding, err := hundredths(fields[2], 1)
				if err != nil {
					return nil, fmt.Errorf("%s: the Bausteuer: %w", fields[0], err)
				}
				sum = community + withBuilding
			} else {
				community, err := hundredths(fields[1], 1)
				if err != nil {
					return nil, fmt.Errorf("%s: the Gemeindesteuer: %w", fields[0], err)
				}
				sum = community
			}
			if current.villages != nil && current.municipality != sum {
				return nil, fmt.Errorf("%s: %d is not the %d of its block", fields[0], sum, current.municipality)
			}
			current.municipality = sum
			var reformed, catholic int64
			var err error
			if current.withBuilding {
				if reformed, err = hundredths(fields[3], 1); err != nil {
					return nil, fmt.Errorf("%s: the Reformed parish: %w", fields[0], err)
				}
				if catholic, err = hundredths(fields[5], 1); err != nil {
					return nil, fmt.Errorf("%s: the Catholic parish: %w", fields[0], err)
				}
			} else {
				if reformed, err = hundredths(fields[2], 1); err != nil {
					return nil, fmt.Errorf("%s: the Reformed parish: %w", fields[0], err)
				}
				if catholic, err = hundredths(fields[4], 1); err != nil {
					return nil, fmt.Errorf("%s: the Catholic parish: %w", fields[0], err)
				}
			}
			current.villages = append(current.villages, glarusVillage{fields[0], reformed, catholic})
		case strings.HasPrefix(trimmed, "Kantonssteuer "):
			if len(fields) >= 2 {
				cantonFigure = strings.TrimSuffix(fields[1], "%")
			}
		case strings.HasPrefix(trimmed, "Bausteuer Kanton "):
			if len(fields) >= 3 {
				building = strings.TrimSuffix(fields[2], "%")
			}
		case !strings.ContainsAny(trimmed, "0123456789") && !legend(trimmed):
			if err := finalize(); err != nil {
				return nil, err
			}
			name := trimmed
			withBuilding := true
			if rest, ok := strings.CutSuffix(name, "ohne Bausteuer"); ok {
				name, withBuilding = strings.TrimSpace(rest), false
			}
			n, err := named(places, "GL", name, nil)
			if err != nil {
				return nil, err
			}
			current = &glarusBlock{number: n, name: name, withBuilding: withBuilding}
		}
	}
	if err := finalize(); err != nil {
		return nil, err
	}
	if cantonFigure != figures[0] || building != figures[1] {
		return nil, fmt.Errorf("the canton's figures are %q and %q, want %q and %q", cantonFigure, building,
			figures[0], figures[1])
	}
	return lines, complete(lines, places)
}
