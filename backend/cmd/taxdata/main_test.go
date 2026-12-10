package main

import (
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// Invented, in the shape of the BFS snapshot: districts and municipalities number their entries each on their own,
// and a canton may have no districts.
const snapshot = string(rune(0xFEFF)) + "HistoricalCode,BfsCode,ValidFrom,ValidTo,Level,Parent,Name,ShortName,Inscription,Radiation,Rec_Type_fr,Rec_Type_de\n" +
	"1,1,12.09.1848,,1,,Zürich,ZH,,,,\n" +
	"2,2,12.09.1848,,1,,Bern,BE,,,,\n" +
	"10,101,12.09.1848,,2,1,Bezirk Affoltern,Affoltern,,,,\n" +
	"10,20,12.09.1848,,3,10,\"Dorf, Ober\",Dorf,,,,\n" +
	"11,5,12.09.1848,,3,10,Aeugst am Albis,Aeugst am Albis,,,,\n" +
	"12,300,12.09.1848,,3,2,Bern,Bern,,,,\n"

const multipliers = `"YEAR","BFSNR","GDE_NAME","STF_O_KIRCHE1","STF_O_KIRCHE2","STF_O_KIRCHE3","STF_REF1","STF_REF2","STF_REF3","STF_KATH1","STF_KATH2","STF_KATH3","STF_CKRKATH1","STF_CKRKATH2","STF_CKRKATH3","JUR_PERS"
2025,5,"Aeugst a.A.",90,0,0,104,0,0,103,0,0,104,0,0,103.5
2026,5,"Aeugst a.A.",92,0,0,106,0,0,105,0,0,106,0,0,105.67
2026,20,"Dorf",112,110,0,123,121,0,122,120,0,126,124,0,122.54
`

func TestMunicipalities(t *testing.T) {
	var out strings.Builder
	if err := Municipalities(strings.NewReader(snapshot), &out); err != nil {
		t.Fatal(err)
	}
	if want := "5,ZH,Aeugst am Albis\n20,ZH,\"Dorf, Ober\"\n300,BE,Bern\n"; out.String() != want {
		t.Errorf("got\n%swant\n%s", out.String(), want)
	}
	for name, in := range map[string]string{
		"empty":           "",
		"no municipality": "HistoricalCode,BfsCode,Level,Parent,Name,ShortName\n1,1,1,,Zürich,ZH\n",
		"no canton above": "HistoricalCode,BfsCode,Level,Parent,Name,ShortName\n11,5,3,10,Aeugst,Aeugst\n",
		"two parents":     "HistoricalCode,BfsCode,Level,Parent,Name,ShortName\n1,1,1,,Zürich,ZH\n2,2,1,,Bern,BE\n2,101,2,1,Bezirk,Bezirk\n11,5,3,2,Aeugst,Aeugst\n",
		"no number":       "HistoricalCode,BfsCode,Level,Parent,Name,ShortName\n1,1,1,,Zürich,ZH\n11,x,3,1,Aeugst,Aeugst\n",
		"not csv":         "a,b\n\"",
	} {
		if err := Municipalities(strings.NewReader(in), &strings.Builder{}); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestZurich(t *testing.T) {
	var out strings.Builder
	if err := Zurich(strings.NewReader(multipliers), &out, 2026); err != nil {
		t.Fatal(err)
	}
	// Each church's multiplier stands alone; a second value marks the municipality as varying.
	if want := "5,92,14,13,14,0\n20,112,11,10,14,1\n"; out.String() != want {
		t.Errorf("got\n%swant\n%s", out.String(), want)
	}
	head := strings.SplitN(multipliers, "\n", 2)[0] + "\n"
	for name, c := range map[string]struct {
		in   string
		year int
	}{
		"year not in it":       {multipliers, 2031},
		"no multiplier":        {head + "2026,5,\"Aeugst a.A.\",,0,0,106,0,0,105,0,0,106,0,0,105.67\n", 2026},
		"no church's":          {head + "2026,5,\"Aeugst a.A.\",92,0,0,x,0,0,105,0,0,106,0,0,105.67\n", 2026},
		"church below its own": {head + "2026,5,\"Aeugst a.A.\",92,0,0,80,0,0,105,0,0,106,0,0,105.67\n", 2026},
		"empty":                {"", 2026},
	} {
		if err := Zurich(strings.NewReader(c.in), &strings.Builder{}, c.year); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	write := func(name, content string) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	snap, mult := write("snapshot.csv", snapshot), write("multipliers.csv", multipliers)
	// Last year's files, which this run replaces.
	write("municipalities_2025-01-01.csv", "old")
	write("zh_2025.csv", "old")
	if err := run([]string{"-municipalities", snap, "-date", "2026-01-01", "-zurich", mult, "-year", "2026", "-out", dir}); err != nil {
		t.Fatal(err)
	}
	data := func() []string {
		t.Helper()
		var names []string
		for _, kind := range []string{"municipalities_*.csv", "zh_*.csv"} {
			found, err := filepath.Glob(filepath.Join(dir, kind))
			if err != nil {
				t.Fatal(err)
			}
			for _, f := range found {
				names = append(names, filepath.Base(f))
			}
		}
		return names
	}
	if got := data(); !slices.Equal(got, []string{"municipalities_2026-01-01.csv", "zh_2026.csv"}) {
		t.Fatalf("files %v, want this year's alone", got)
	}
	for name, want := range map[string]string{"municipalities_2026-01-01.csv": "5,ZH,Aeugst am Albis\n", "zh_2026.csv": "5,92,14,13,14,0\n"} {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !strings.HasPrefix(string(got), want) {
			t.Errorf("%s: %q, err %v", name, got, err)
		}
	}
	for name, args := range map[string][]string{
		"no out":           {"-municipalities", snap, "-date", "2026-01-01"},
		"unknown flag":     {"-nope"},
		"no date":          {"-municipalities", snap, "-out", dir},
		"no year":          {"-zurich", mult, "-out", dir},
		"missing download": {"-municipalities", filepath.Join(dir, "none.csv"), "-date", "2027-01-01", "-out", dir},
		"out is no folder": {"-municipalities", snap, "-date", "2027-01-01", "-out", filepath.Join(dir, "none")},
		"bad download":     {"-zurich", snap, "-year", "2027", "-out", dir},
		"bad snapshot":     {"-municipalities", mult, "-date", "2027-01-01", "-out", dir},
		// The snapshot converts, the multipliers have no such year: neither file is replaced.
		"one of two bad": {"-municipalities", snap, "-date", "2027-01-01", "-zurich", mult, "-year", "2027", "-out", dir},
	} {
		if err := run(args); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	// A run that failed left what was there.
	if got := data(); !slices.Equal(got, []string{"municipalities_2026-01-01.csv", "zh_2026.csv"}) {
		t.Errorf("after failed runs: files %v", got)
	}
}
