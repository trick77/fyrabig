// Command taxdata turns official downloads into the files package tax embeds, so that the yearly update is a
// download and one run rather than typing. It reads files, never the network:
//
//	go run ./cmd/taxdata -municipalities snapshot.csv -date 2026-01-01 -out internal/tax/data
//	go run ./cmd/taxdata -canton BE -multipliers gemeindeanlagen_de_fr.xlsx -year 2026 -out internal/tax/data
//	go run ./cmd/taxdata -canton FR -multipliers communes=a.xlsx,catholic=b.csv,reformed=c.csv -year 2026 -out internal/tax/data
//
// What a file stands for goes into its name; the one it replaces is removed. A list has to name every municipality
// the directory of municipalities in -out has for the canton, and one without BFS numbers is matched against it by
// name: the directory comes first.
//
// The downloads:
//   - municipalities: the official directory of municipalities of the Federal Statistical Office (BFS), as it stands
//     on one day: https://www.agvchapp.bfs.admin.ch/api/communes/snapshot?date=01-01-2026
//   - the multipliers of a canton's municipalities and parishes: see cantons.go.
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
	date := fs.String("date", "", "the day the snapshot stands for (YYYY-MM-DD)")
	canton := fs.String("canton", "", "the canton -multipliers is of (two letters)")
	multipliers := fs.String("multipliers", "", "the canton's list of multipliers, as downloaded; several as label=path,...")
	year := fs.Int("year", 0, "the tax year to take the multipliers of")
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
	var directory []byte
	if *municipalities != "" {
		if _, err := time.Parse(time.DateOnly, *date); err != nil {
			return errors.New("-municipalities needs -date, the day of the snapshot (YYYY-MM-DD)")
		}
		download, err := os.ReadFile(*municipalities) //nolint:gosec // the paths are the arguments of whoever runs it
		if err != nil {
			return err
		}
		var converted bytes.Buffer
		if err := Municipalities(bytes.NewReader(download), &converted); err != nil {
			return fmt.Errorf("%s: %w", *municipalities, err)
		}
		directory = converted.Bytes()
		files = append(files, file{"municipalities_", *date, directory})
	}
	if *multipliers == "" && (*canton != "" || *year != 0) {
		return errors.New("-canton and -year need -multipliers, the canton's list")
	}
	if *municipalities == "" && *multipliers == "" {
		return errors.New("nothing to convert: name -municipalities or -multipliers")
	}
	if *multipliers != "" {
		gather, several := gathered[*canton]
		convert, ok := cantons[*canton]
		if !several && !ok {
			return fmt.Errorf("-multipliers needs -canton, one of %s", strings.Join(known(), ", "))
		}
		if *year <= 0 {
			return errors.New("-multipliers needs -year")
		}
		if directory == nil {
			var err error
			if directory, err = embedded(*out); err != nil {
				return err
			}
		}
		places, err := placesOf(directory, *canton)
		if err != nil {
			return err
		}
		var lines []line
		if several {
			downloads, err := labelled(*multipliers)
			if err != nil {
				return err
			}
			if lines, err = gather(downloads, *year, places); err != nil {
				return fmt.Errorf("%s: %w", *multipliers, err)
			}
		} else {
			if strings.Contains(*multipliers, "=") {
				return fmt.Errorf("%s: a labelled list is only for a canton whose list comes in several files", *multipliers)
			}
			download, err := os.ReadFile(*multipliers) //nolint:gosec // as above
			if err != nil {
				return err
			}
			if lines, err = convert(download, *year, places); err != nil {
				return fmt.Errorf("%s: %w", *multipliers, err)
			}
		}
		files = append(files, file{strings.ToLower(*canton) + "_", strconv.Itoa(*year), written(lines)})
	}
	for _, f := range files {
		if err := replace(*out, f.kind, f.stamp, f.data); err != nil {
			return err
		}
	}
	return nil
}

// labelled reads a comma-separated list of label=path downloads.
func labelled(list string) (map[string][]byte, error) {
	downloads := map[string][]byte{}
	for _, item := range strings.Split(list, ",") {
		label, path, ok := strings.Cut(item, "=")
		if !ok || label == "" || path == "" {
			return nil, fmt.Errorf("%q: a labelled list is label=path,label=path", item)
		}
		if _, twice := downloads[label]; twice {
			return nil, fmt.Errorf("label %q twice", label)
		}
		data, err := os.ReadFile(path) //nolint:gosec // the paths are the arguments of whoever runs it
		if err != nil {
			return nil, err
		}
		downloads[label] = data
	}
	return downloads, nil
}

// embedded is the directory of municipalities already in dir.
func embedded(dir string) ([]byte, error) {
	found, err := filepath.Glob(filepath.Join(dir, "municipalities_*.csv"))
	if err != nil {
		return nil, err
	}
	if len(found) != 1 {
		return nil, fmt.Errorf("%s: %d directories of municipalities, want one", dir, len(found))
	}
	return os.ReadFile(found[0]) //nolint:gosec // as above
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
