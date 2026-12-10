package tax

import (
	"embed"
	"encoding/csv"
	"fmt"
	"strconv"
	"sync"
)

// The files under data are written by cmd/taxdata from official downloads; nothing in them is typed by hand.
//
//go:embed data/*.csv
var files embed.FS

// MunicipalitiesAsOf is the day the embedded directory of municipalities stands for: the snapshot of the Federal
// Statistical Office's official directory (Amtliches Gemeindeverzeichnis der Schweiz) of that day.
const MunicipalitiesAsOf = "2026-01-01"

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
	byNumber map[int]Municipality
	byCanton map[string][]Municipality
} {
	const name = "municipalities.csv"
	d := struct {
		byNumber map[int]Municipality
		byCanton map[string][]Municipality
	}{map[int]Municipality{}, map[string][]Municipality{}}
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

// Known tells whether the official directory has a municipality of that number.
func Known(number int) bool {
	_, ok := directory().byNumber[number]
	return ok
}

// zurichMultiplierYear is the tax year the embedded multipliers of Zurich's municipalities and parishes hold for:
// Statistisches Amt des Kantons Zürich, "Steuerfüsse der Zürcher Gemeinden", time series since 2012.
const zurichMultiplierYear = 2026

var zurichRates = sync.OnceValue(func() map[int]*Multipliers {
	name := fmt.Sprintf("zh_%d.csv", zurichMultiplierYear)
	out := map[int]*Multipliers{}
	for _, row := range records(name) {
		out[int(number(name, row[0]))] = &Multipliers{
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
