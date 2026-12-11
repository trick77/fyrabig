package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
)

// Fribourg reads the canton's communal coefficients from the workbook "Coefficients et taux d'impôts" (sheet
// "Worksheet": a cell "Statistiques <year>", one row per commune with its federal number, name and the natural
// persons' coefficient in percent) and the two open-data tables of the Catholic and Reformed parish coefficients, both
// with one row per parish. A commune with several parishes takes its first row's figure and varies when its rows
// differ; without a row it has no church tax. No Christ Catholic parish tax is on record.
func Fribourg(downloads map[string][]byte, year int, places map[string]int) ([]line, error) {
	labels := []string{"communes", "catholic", "reformed"}
	for _, label := range labels {
		if _, ok := downloads[label]; !ok {
			return nil, fmt.Errorf("needs the labels %s", strings.Join(labels, ", "))
		}
	}
	for label := range downloads {
		ok := false
		for _, want := range labels {
			if label == want {
				ok = true
			}
		}
		if !ok {
			return nil, fmt.Errorf("unknown label %q, want %s", label, strings.Join(labels, ", "))
		}
	}
	known := map[int]bool{}
	for _, number := range places {
		known[number] = true
	}
	rows, err := sheet(downloads["communes"], "Worksheet")
	if err != nil {
		return nil, err
	}
	stamp := "Statistiques " + strconv.Itoa(year)
	found := false
	for _, row := range rows {
		for _, cell := range row {
			if cell == stamp {
				found = true
			}
		}
	}
	if !found {
		return nil, fmt.Errorf("no %q", stamp)
	}
	coefficients := map[int]int64{}
	for _, row := range rows {
		number, err := strconv.Atoi(row["A"])
		if err != nil {
			continue
		}
		if !known[number] {
			return nil, fmt.Errorf("commune %d is no commune of the canton", number)
		}
		if coefficients[number], err = hundredths(row["C"], 1); err != nil {
			return nil, fmt.Errorf("%s: the coefficient: %w", row["B"], err)
		}
	}
	catholic, catholicVaries, err := fribourgParishes(downloads["catholic"], year, known)
	if err != nil {
		return nil, fmt.Errorf("catholic: %w", err)
	}
	reformed, reformedVaries, err := fribourgParishes(downloads["reformed"], year, known)
	if err != nil {
		return nil, fmt.Errorf("reformed: %w", err)
	}
	var lines []line
	for number, coefficient := range coefficients {
		lines = append(lines, line{
			Number: number, Municipality: coefficient, Reformed: reformed[number], Catholic: catholic[number],
			Varies: catholicVaries[number] || reformedVaries[number],
		})
	}
	return lines, complete(lines, places)
}

// fribourgParishes reads one open-data table of parish coefficients: the first row of a commune gives its figure,
// further rows make it vary when their figure differs.
func fribourgParishes(download []byte, year int, known map[int]bool) (map[int]int64, map[int]bool, error) {
	reader := csv.NewReader(bytes.NewReader(bytes.TrimPrefix(download, []byte("\xef\xbb\xbf"))))
	reader.Comma = ';'
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, nil, err
	}
	if len(rows) == 0 {
		return nil, nil, fmt.Errorf("empty")
	}
	column := map[string]int{}
	for i, name := range rows[0] {
		column[name] = i
	}
	names := []string{"Année", "Commune id", "Coefficient impôt revenu"}
	for _, name := range names {
		if _, ok := column[name]; !ok {
			return nil, nil, fmt.Errorf("no column %q", name)
		}
	}
	first, varies := map[int]int64{}, map[int]bool{}
	for _, row := range rows[1:] {
		if len(row) <= column[names[2]] {
			return nil, nil, fmt.Errorf("a row is too short")
		}
		if row[column["Année"]] != strconv.Itoa(year) {
			return nil, nil, fmt.Errorf("a row is of %s, not of %d", row[column["Année"]], year)
		}
		number, err := strconv.Atoi(row[column["Commune id"]])
		if err != nil {
			return nil, nil, fmt.Errorf("commune %q: %w", row[column["Commune id"]], err)
		}
		if !known[number] {
			return nil, nil, fmt.Errorf("commune %d is no commune of the canton", number)
		}
		value, err := hundredths(row[column[names[2]]], 1)
		if err != nil {
			return nil, nil, fmt.Errorf("commune %d: %w", number, err)
		}
		before, ok := first[number]
		if !ok {
			first[number] = value
		} else if before != value {
			varies[number] = true
		}
	}
	return first, varies, nil
}
