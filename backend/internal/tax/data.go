package tax

import (
	"embed"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"
	"sync"
)

// The files under data are written by cmd/taxdata from official downloads; nothing in them is typed by hand. What a
// file stands for is in its name (municipalities_2026-01-01.csv, zh_2026.csv), so a new one cannot be embedded and
// go unused: there is one of each kind, and the code reads whichever is there.
//
//go:embed data/*.csv
var files embed.FS

// only finds the one embedded file of a kind and what its name says after the prefix.
func only(prefix string) (name, stamp string) {
	entries, err := files.ReadDir("data")
	if err != nil {
		panic(err)
	}
	for _, e := range entries {
		rest, ok := strings.CutPrefix(e.Name(), prefix)
		if !ok {
			continue
		}
		if name != "" {
			panic(fmt.Errorf("data: %s and %s, want one", name, e.Name()))
		}
		name, stamp = e.Name(), strings.TrimSuffix(rest, ".csv")
	}
	if name == "" {
		panic(fmt.Errorf("data: no %s*.csv", prefix))
	}
	return name, stamp
}

// MunicipalitiesAsOf is the day the embedded directory of municipalities stands for (YYYY-MM-DD): the snapshot of
// the Federal Statistical Office's official directory (Amtliches Gemeindeverzeichnis der Schweiz) of that day.
func MunicipalitiesAsOf() string {
	return directory().asOf
}

// Municipality is one entry of the official directory: its BFS number, which is what the profile stores, and its
// official name.
type Municipality struct {
	Number int    `json:"number"`
	Name   string `json:"name"`
	canton string
}

// Multipliers is what one municipality levies in one tax year, in percent of the canton's simple tax: its own
// multiplier, and each church's by confession.
type Multipliers struct {
	Municipality int64
	Church       map[string]int64
	// Varies is set where parts of the municipality (school or parish) levy differently: the figures are those of
	// the first part the source lists.
	Varies bool
}

// The confessions a church tax is known for. None is everyone else: no church tax.
const (
	Reformed       = "reformed"
	Catholic       = "catholic"
	ChristCatholic = "christ_catholic"
	None           = "none"
)

// Confessions lists the codes a profile may hold.
var Confessions = []string{Reformed, Catholic, ChristCatholic, None}

func records(name string) [][]string {
	f, err := files.Open("data/" + name)
	if err != nil {
		panic(err)
	}
	defer func() { _ = f.Close() }()
	rows, err := csv.NewReader(f).ReadAll()
	if err != nil {
		panic(fmt.Errorf("%s: %w", name, err))
	}
	return rows
}

func number(name, v string) int64 {
	n, err := strconv.ParseInt(v, 10, 64)
	if err != nil {
		panic(fmt.Errorf("%s: %w", name, err))
	}
	return n
}

// directory is the embedded directory, by BFS number and in its own order (by number) per canton.
var directory = sync.OnceValue(func() struct {
	asOf     string
	byNumber map[int]Municipality
	byCanton map[string][]Municipality
} {
	name, asOf := only("municipalities_")
	d := struct {
		asOf     string
		byNumber map[int]Municipality
		byCanton map[string][]Municipality
	}{asOf, map[int]Municipality{}, map[string][]Municipality{}}
	for _, row := range records(name) {
		m := Municipality{Number: int(number(name, row[0])), Name: row[2], canton: row[1]}
		d.byNumber[m.Number] = m
		d.byCanton[m.canton] = append(d.byCanton[m.canton], m)
	}
	return d
})

// Municipalities lists the municipalities of a canton (its two-letter code), by BFS number; nil for a canton there
// is none.
func Municipalities(canton string) []Municipality {
	return directory().byCanton[canton]
}

// zurichRates is the multipliers of Zurich's municipalities and parishes and the tax year they hold for:
// Statistisches Amt des Kantons Zürich, "Steuerfüsse der Zürcher Gemeinden", time series since 2012.
var zurichRates = sync.OnceValue(func() struct {
	year     int
	byNumber map[int]*Multipliers
} {
	name, year := only("zh_")
	out := struct {
		year     int
		byNumber map[int]*Multipliers
	}{int(number(name, year)), map[int]*Multipliers{}}
	for _, row := range records(name) {
		out.byNumber[int(number(name, row[0]))] = &Multipliers{
			Municipality: number(name, row[1]),
			Church: map[string]int64{
				Reformed:       number(name, row[2]),
				Catholic:       number(name, row[3]),
				ChristCatholic: number(name, row[4]),
			},
			Varies: row[5] == "1",
		}
	}
	return out
})
