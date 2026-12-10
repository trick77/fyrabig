// Command taxdata turns official downloads into the files package tax embeds, so that the yearly update is a
// download and one run rather than typing. It reads files, never the network:
//
//	go run ./cmd/taxdata -municipalities snapshot.csv -date 2026-01-01 -zurich timeseries.csv -year 2026 \
//	    -out internal/tax/data
//
// What a file stands for goes into its name; the one it replaces is removed.
//
// The downloads:
//   - municipalities: the official directory of municipalities of the Federal Statistical Office (BFS), as it stands
//     on one day: https://www.agvchapp.bfs.admin.ch/api/communes/snapshot?date=01-01-2026
//   - zurich: the municipal multipliers of the canton of Zurich since 2012, Statistisches Amt des Kantons Zürich:
//     https://www.web.statistik.zh.ch/ogd/data/steuerfuesse/kanton_zuerich_stf_timeseries.csv
package main

import (
	"bytes"
	"cmp"
	"encoding/csv"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "taxdata:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	fs := flag.NewFlagSet("taxdata", flag.ContinueOnError)
	municipalities := fs.String("municipalities", "", "BFS snapshot of the directory of municipalities (CSV)")
	zurich := fs.String("zurich", "", "Zurich's multipliers since 2012 (CSV)")
	date := fs.String("date", "", "the day the snapshot stands for (YYYY-MM-DD)")
	year := fs.Int("year", 0, "the tax year to take Zurich's multipliers of")
	out := fs.String("out", "", "directory to write to")
	if err := fs.Parse(args); err != nil {
		return err
	}
	if *out == "" {
		return errors.New("-out is required")
	}
	// Nothing is written unless every download converts: the files belong together.
	type file struct {
		kind, stamp string
		data        []byte
	}
	var files []file
	if *municipalities != "" {
		if _, err := time.Parse(time.DateOnly, *date); err != nil {
			return errors.New("-municipalities needs -date, the day of the snapshot (YYYY-MM-DD)")
		}
		data, err := convert(*municipalities, Municipalities)
		if err != nil {
			return err
		}
		files = append(files, file{"municipalities_", *date, data})
	}
	if *zurich != "" {
		if *year <= 0 {
			return errors.New("-zurich needs -year")
		}
		data, err := convert(*zurich, func(r io.Reader, w io.Writer) error { return Zurich(r, w, *year) })
		if err != nil {
			return err
		}
		files = append(files, file{"zh_", strconv.Itoa(*year), data})
	}
	for _, f := range files {
		if err := replace(*out, f.kind, f.stamp, f.data); err != nil {
			return err
		}
	}
	return nil
}

// convert is the download as package tax embeds it.
func convert(from string, f func(io.Reader, io.Writer) error) ([]byte, error) {
	in, err := os.Open(from) //nolint:gosec // the paths are the arguments of whoever runs it
	if err != nil {
		return nil, err
	}
	defer func() { _ = in.Close() }()
	var converted bytes.Buffer
	if err := f(in, &converted); err != nil {
		return nil, fmt.Errorf("%s: %w", from, err)
	}
	return converted.Bytes(), nil
}

// replace writes dir/<kind><stamp>.csv and removes the files of that kind it replaces: package tax reads the one
// that is there.
func replace(dir, kind, stamp string, data []byte) error {
	to := filepath.Join(dir, kind+stamp+".csv")
	if err := os.WriteFile(to, data, 0o644); err != nil { //nolint:gosec // the path is an argument of whoever runs it; data anyone may read
		return err
	}
	before, err := filepath.Glob(filepath.Join(dir, kind+"*.csv"))
	if err != nil {
		return err
	}
	for _, old := range before {
		if old != to {
			if err := os.Remove(old); err != nil {
				return err
			}
		}
	}
	return nil
}

// table reads a CSV with a header line into one map per row. The downloads start with a byte order mark.
func table(r io.Reader) ([]map[string]string, error) {
	rows, err := csv.NewReader(r).ReadAll()
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, errors.New("empty")
	}
	head := rows[0]
	head[0] = strings.TrimPrefix(head[0], string(rune(0xFEFF)))
	out := make([]map[string]string, 0, len(rows)-1)
	for _, row := range rows[1:] {
		m := make(map[string]string, len(head))
		for i, name := range head {
			m[name] = row[i]
		}
		out = append(out, m)
	}
	return out, nil
}

// The levels of the BFS directory: a municipality lies in a district, or in a canton that has none.
const (
	levelCanton       = "1"
	levelDistrict     = "2"
	levelMunicipality = "3"
)

// Municipalities writes "number,canton,name" for every municipality of a BFS snapshot, by number.
func Municipalities(r io.Reader, w io.Writer) error {
	rows, err := table(r)
	if err != nil {
		return err
	}
	// Cantons, districts and municipalities number their entries each on their own: only the level above tells
	// which entry a parent is.
	type key struct{ level, code string }
	byCode := map[key]map[string]string{}
	for _, row := range rows {
		byCode[key{row["Level"], row["HistoricalCode"]}] = row
	}
	canton := func(row map[string]string) (string, error) {
		district, inDistrict := byCode[key{levelDistrict, row["Parent"]}]
		above, inCanton := byCode[key{levelCanton, row["Parent"]}]
		if inDistrict && inCanton {
			// Nothing in the row says which of the two is meant: better no file than a wrong canton.
			return "", fmt.Errorf("%q lies in %q, which is both a district and a canton", row["Name"], row["Parent"])
		}
		if inDistrict {
			above, inCanton = byCode[key{levelCanton, district["Parent"]}]
		}
		if !inCanton {
			return "", fmt.Errorf("no canton above %q", row["Name"])
		}
		return above["ShortName"], nil
	}
	type entry struct {
		number       int
		canton, name string
	}
	var list []entry
	for _, row := range rows {
		if row["Level"] != levelMunicipality {
			continue
		}
		number, err := strconv.Atoi(row["BfsCode"])
		if err != nil {
			return fmt.Errorf("municipality %q: %w", row["Name"], err)
		}
		c, err := canton(row)
		if err != nil {
			return err
		}
		list = append(list, entry{number, c, row["Name"]})
	}
	if len(list) == 0 {
		return errors.New("no municipality in it")
	}
	slices.SortFunc(list, func(a, b entry) int { return cmp.Compare(a.number, b.number) })
	out := csv.NewWriter(w)
	for _, e := range list {
		_ = out.Write([]string{strconv.Itoa(e.number), e.canton, e.name})
	}
	out.Flush()
	return out.Error()
}

// Zurich writes "number,municipality,reformed,catholic,christ_catholic,varies" for one year of Zurich's multipliers,
// in percent of the simple state tax. The download gives each church's multiplier together with the municipality's;
// here it stands alone. Up to three values per column are a municipality whose parts (school or parish) levy
// differently: the first is written and varies set to 1.
func Zurich(r io.Reader, w io.Writer, year int) error {
	rows, err := table(r)
	if err != nil {
		return err
	}
	out := csv.NewWriter(w)
	found := false
	for _, row := range rows {
		if row["YEAR"] != strconv.Itoa(year) {
			continue
		}
		found = true
		num := func(column string) (int, error) {
			v, err := strconv.Atoi(row[column])
			if err != nil || v <= 0 {
				return 0, fmt.Errorf("%s %s: %q is no multiplier", row["GDE_NAME"], column, row[column])
			}
			return v, nil
		}
		base, err := num("STF_O_KIRCHE1")
		if err != nil {
			return err
		}
		line := []string{row["BFSNR"], strconv.Itoa(base)}
		for _, column := range []string{"STF_REF1", "STF_KATH1", "STF_CKRKATH1"} {
			with, err := num(column)
			if err != nil {
				return err
			}
			if with < base {
				return fmt.Errorf("%s %s: below the municipality's own", row["GDE_NAME"], column)
			}
			line = append(line, strconv.Itoa(with-base))
		}
		varies := "0"
		for _, column := range []string{"STF_O_KIRCHE2", "STF_REF2", "STF_KATH2", "STF_CKRKATH2"} {
			if v := row[column]; v != "" && v != "0" {
				varies = "1"
			}
		}
		_ = out.Write(append(line, varies))
	}
	if !found {
		return fmt.Errorf("no row for %d", year)
	}
	out.Flush()
	return out.Error()
}
