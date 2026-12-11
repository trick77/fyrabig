package main

import (
	"bytes"
	"encoding/csv"
	"errors"
	"fmt"
	"strconv"
)

// thurgauState is the canton's own multiplier in hundredths of a percent of the simple tax, by tax year: 109 percent
// for 2026. Amt für Daten und Statistik des Kantons Thurgau, dataset "Staatssteuerfuss Kanton Thurgau" (sk-stat-74,
// row "2026;109"): https://data.tg.ch/api/explore/v2.1/catalog/datasets/sk-stat-74/exports/csv. StG (RB 640.1) § 6:
// the Grosser Rat sets it every year.
var thurgauState = map[int]int64{2026: 109_00}

// Thurgau reads the dataset "Gesamtsteuerfüsse der Thurgauer Gemeinden" (sk-stat-70): one row per municipality and
// year, with its total multipliers in percent of the simple tax, the canton's included. The political municipality's
// total holds that of its school municipalities as well, each church's total the parishes' on top of the
// municipality's. The canton's own multiplier is taken out of each, so that a line holds what the municipality and
// each church levy on their own. Where school or church parishes cut across a municipality, the dataset gives the
// figure of the most populous parts that share a multiplier; the list names one figure only, so a line never varies.
func Thurgau(download []byte, year int, places map[string]int) ([]line, error) {
	state, ok := thurgauState[year]
	if !ok {
		return nil, fmt.Errorf("no state multiplier for %d", year)
	}
	known := map[int]bool{}
	for _, number := range places {
		known[number] = true
	}
	r := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(download, []byte("\xef\xbb\xbf"))))
	r.Comma = ';'
	rows, err := r.ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errors.New("empty")
	}
	head := rows[0]
	column := map[string]int{}
	for i, name := range head {
		column[name] = i
	}
	names := []string{"bfs_nr_gemeinde", "jahr", "gesamtsteuerfuss_evang", "gesamtsteuerfuss_kath",
		"gesamtsteuerfuss_konfessionslos"}
	for _, name := range names {
		if _, ok := column[name]; !ok {
			return nil, fmt.Errorf("no column %q", name)
		}
	}
	var lines []line
	for _, row := range rows[1:] {
		if len(row) != len(head) {
			return nil, fmt.Errorf("row of %d fields, want %d", len(row), len(head))
		}
		if row[column["jahr"]] != strconv.Itoa(year) {
			continue
		}
		number, err := strconv.Atoi(row[column["bfs_nr_gemeinde"]])
		if err != nil {
			return nil, fmt.Errorf("municipality %q: %w", row[column["bfs_nr_gemeinde"]], err)
		}
		if !known[number] {
			return nil, fmt.Errorf("municipality %d is no municipality of the directory", number)
		}
		var total [3]int64
		for i, name := range names[2:] {
			if total[i], err = hundredths(row[column[name]], 1); err != nil {
				return nil, fmt.Errorf("municipality %d, %s: %w", number, name, err)
			}
		}
		reformed, catholic, without := total[0], total[1], total[2]
		l := line{Number: number, Municipality: without - state, Reformed: reformed - without, Catholic: catholic - without}
		if l.Municipality < 0 {
			return nil, fmt.Errorf("municipality %d: total %d is below the canton's %d", number, without, state)
		}
		if l.Reformed < 0 || l.Catholic < 0 {
			return nil, fmt.Errorf("municipality %d: a church's total is below the municipality's %d", number, without)
		}
		lines = append(lines, l)
	}
	if len(lines) == 0 {
		return nil, fmt.Errorf("no row for %d", year)
	}
	return lines, complete(lines, places)
}
