package main

import (
	"archive/zip"
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strconv"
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

const zurichSeries = `"YEAR","BFSNR","GDE_NAME","STF_O_KIRCHE1","STF_O_KIRCHE2","STF_O_KIRCHE3","STF_REF1","STF_REF2","STF_REF3","STF_KATH1","STF_KATH2","STF_KATH3","STF_CKRKATH1","STF_CKRKATH2","STF_CKRKATH3","JUR_PERS"
2025,5,"Aeugst a.A.",90,0,0,104,0,0,103,0,0,104,0,0,103.5
2026,5,"Aeugst a.A.",92,0,0,106,0,0,105,0,0,106,0,0,105.67
2026,20,"Dorf",112,110,0,123,121,0,122,120,0,126,124,0,122.54
`

// workbook is an Excel workbook with one sheet after a first one that is not asked for. Texts go through the
// table of shared texts, numbers stand in their cells, as Excel writes them.
func workbook(t *testing.T, name string, rows [][]string) []byte {
	t.Helper()
	var texts []string
	var cells strings.Builder
	for r, row := range rows {
		fmt.Fprintf(&cells, `<row r="%d">`, r+1)
		for c, v := range row {
			ref := string(rune('A'+c)) + strconv.Itoa(r+1)
			switch _, err := strconv.ParseFloat(v, 64); {
			case v == "":
			case err == nil:
				fmt.Fprintf(&cells, `<c r="%s"><v>%s</v></c>`, ref, v)
			default:
				fmt.Fprintf(&cells, `<c r="%s" t="s"><v>%d</v></c>`, ref, len(texts))
				texts = append(texts, v)
			}
		}
		cells.WriteString(`</row>`)
	}
	var shared strings.Builder
	for i, text := range texts {
		// Excel splits a text into runs where its formatting changes.
		if i%2 == 1 && len(text) > 1 {
			fmt.Fprintf(&shared, `<si><r><t>%s</t></r><r><t>%s</t></r></si>`, text[:1], text[1:])
			continue
		}
		fmt.Fprintf(&shared, `<si><t>%s</t></si>`, text)
	}
	const ns = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"`
	var buf bytes.Buffer
	z := zip.NewWriter(&buf)
	for file, content := range map[string]string{
		"xl/workbook.xml": `<workbook ` + ns + ` xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>` +
			`<sheet name="Notes" sheetId="1" r:id="rId1"/><sheet name="` + name + `" sheetId="2" r:id="rId2"/></sheets></workbook>`,
		"xl/_rels/workbook.xml.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
			`<Relationship Id="rId1" Target="worksheets/sheet1.xml"/><Relationship Id="rId2" Target="worksheets/sheet2.xml"/></Relationships>`,
		"xl/sharedStrings.xml":     `<sst ` + ns + `>` + shared.String() + `</sst>`,
		"xl/worksheets/sheet1.xml": `<worksheet ` + ns + `><sheetData><row r="1"><c r="A1" t="inlineStr"><is><t>not this one</t></is></c></row></sheetData></worksheet>`,
		"xl/worksheets/sheet2.xml": `<worksheet ` + ns + `><sheetData>` + cells.String() + `</sheetData></worksheet>`,
	} {
		w, err := z.Create(file)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte(content)); err != nil {
			t.Fatal(err)
		}
	}
	if err := z.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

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

// converted is what a list becomes in the embedded file.
func converted(t *testing.T, convert converter, download []byte, year int, places map[string]int) string {
	t.Helper()
	lines, err := convert(download, year, places)
	if err != nil {
		t.Fatal(err)
	}
	return string(written(lines))
}

// refused checks that each download is turned down.
func refused(t *testing.T, convert converter, year int, places map[string]int, downloads map[string][]byte) {
	t.Helper()
	for name, download := range downloads {
		if _, err := convert(download, year, places); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

// A workbook of numbers and inline texts has no table of shared texts, and may name its sheet from the root.
func TestSheetWithoutSharedTexts(t *testing.T) {
	const ns = `xmlns="http://schemas.openxmlformats.org/spreadsheetml/2006/main"`
	for name, target := range map[string]string{"relative": "worksheets/sheet1.xml", "from the root": "/xl/worksheets/sheet1.xml"} {
		var buf bytes.Buffer
		z := zip.NewWriter(&buf)
		for file, content := range map[string]string{
			"xl/workbook.xml": `<workbook ` + ns + ` xmlns:r="http://schemas.openxmlformats.org/officeDocument/2006/relationships"><sheets>` +
				`<sheet name="List" sheetId="1" r:id="rId1"/></sheets></workbook>`,
			"xl/_rels/workbook.xml.rels": `<Relationships xmlns="http://schemas.openxmlformats.org/package/2006/relationships">` +
				`<Relationship Id="rId1" Target="` + target + `"/></Relationships>`,
			"xl/worksheets/sheet1.xml": `<worksheet ` + ns + `><sheetData><row r="1"><c r="A1" t="inlineStr"><is><t>Bern</t></is></c>` +
				`<c r="B1"><v>1.54</v></c></row></sheetData></worksheet>`,
		} {
			w, err := z.Create(file)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := w.Write([]byte(content)); err != nil {
				t.Fatal(err)
			}
		}
		if err := z.Close(); err != nil {
			t.Fatal(err)
		}
		rows, err := sheet(buf.Bytes(), "List")
		if err != nil || len(rows) != 1 || rows[0]["A"] != "Bern" || rows[0]["B"] != "1.54" {
			t.Errorf("%s: rows %v, err %v", name, rows, err)
		}
	}
}

func TestZurich(t *testing.T) {
	// Each church's multiplier stands alone; a second value marks the municipality as varying.
	if got, want := converted(t, Zurich, []byte(zurichSeries), 2026, nil), "5,9200,1400,1300,1400,0\n20,11200,1100,1000,1400,1\n"; got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	head := strings.SplitN(zurichSeries, "\n", 2)[0] + "\n"
	// A municipality of the directory the series has no row for.
	if _, err := Zurich([]byte(zurichSeries), 2026, map[string]int{"DORF": 20, "AEUGST AM ALBIS": 5, "ZURICH": 261}); err == nil {
		t.Error("a municipality missing: want an error")
	}
	refused(t, Zurich, 2026, nil, map[string][]byte{
		"year not in it":       []byte(head + "2025,5,\"Aeugst a.A.\",90,0,0,104,0,0,103,0,0,104,0,0,103.5\n"),
		"no multiplier":        []byte(head + "2026,5,\"Aeugst a.A.\",,0,0,106,0,0,105,0,0,106,0,0,105.67\n"),
		"no church's":          []byte(head + "2026,5,\"Aeugst a.A.\",92,0,0,x,0,0,105,0,0,106,0,0,105.67\n"),
		"church below its own": []byte(head + "2026,5,\"Aeugst a.A.\",92,0,0,80,0,0,105,0,0,106,0,0,105.67\n"),
		"no number":            []byte(head + "2026,x,\"Aeugst a.A.\",92,0,0,106,0,0,105,0,0,106,0,0,105.67\n"),
		"empty":                nil,
	})
}

func TestBern(t *testing.T) {
	head := []string{"STJ", "BFS-Nr.", "Gde Name", "Anlage Gde NP", "Anlage Gde JP", "reformiert", "römisch-katholisch", "christ-katholisch"}
	rows := [][]string{
		{"Steueranlagen"},
		head,
		{"2025", "351", "Bern", "1.54", "1.54", "0.184", "0.19", "0.276"},
		// As Excel stores 0.28 and 0.1871.
		{"2026", "351", "Bern", "1.54", "1.54", "0.18709999999999999", "0.19", "0.28000000000000003"},
		// A municipality cut across by parishes: the first part's figures, and it varies.
		{"2026", "304", "Kallnach (Golaten)", "1.45", "1.45", "0.2185", "0.19", "0.276"},
		{"2026", "304", "Kallnach (Kallnach/Niederried)", "1.45", "1.45", "0.161", "0.19", "0.28"},
		// Two parts that levy the same: nothing varies.
		{"2026", "305", "Kappelen-1", "1.6", "1.85", "0.16", "0.19", "0.28"},
		{"2026", "305", "Kappelen-2", "1.6", "1.85", "0.16", "0.19", "0.28"},
	}
	want := "304,14500,2185,1900,2760,1\n305,16000,1600,1900,2800,0\n351,15400,1871,1900,2800,0\n"
	if got := converted(t, Bern, workbook(t, "Daten Gde", rows), 2026, nil); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	if _, err := Bern(workbook(t, "Daten Gde", rows), 2026, map[string]int{"BERN": 351, "KALLNACH": 304, "KAPPELEN": 305, "THUN": 942}); err == nil {
		t.Error("a municipality missing: want an error")
	}
	refused(t, Bern, 2026, nil, map[string][]byte{
		"no workbook":    []byte("no zip"),
		"no such sheet":  workbook(t, "Other", rows),
		"no header":      workbook(t, "Daten Gde", rows[2:]),
		"column missing": workbook(t, "Daten Gde", [][]string{head[:7], rows[3][:7]}),
		"year not in it": workbook(t, "Daten Gde", rows[:3]),
		"no number":      workbook(t, "Daten Gde", [][]string{head, {"2026", "x", "Bern", "1.54", "1.54", "0.184", "0.19", "0.276"}}),
		"no multiplier":  workbook(t, "Daten Gde", [][]string{head, {"2026", "351", "Bern", "prov.", "1.54", "0.184", "0.19", "0.276"}}),
	})
}

func TestVaud(t *testing.T) {
	rows := [][]string{
		{"Taux d'imposition"},
		{"No OFS", "District / Commune", "2025", "2026 (6)"},
		{"", "Canton", "67.9", "67.8"},
		{"", "Aigle", "", ""},
		{"5401", "Aigle", "68", "66.5"},
		{"5871", "L'Abbaye", "77.2", "77.36"},
	}
	// The communes of the Vallée de Joux vary: their fractions levy on top.
	if got, want := converted(t, Vaud, workbook(t, "Annuaire-site", rows), 2026, nil), "5401,6650,0,0,0,0\n5871,7736,0,0,0,1\n"; got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	if got := converted(t, Vaud, workbook(t, "Annuaire-site", rows), 2025, nil); !strings.HasPrefix(got, "5401,6800,") {
		t.Errorf("2025: %s", got)
	}
	refused(t, Vaud, 2026, nil, map[string][]byte{
		"no header":      workbook(t, "Annuaire-site", rows[2:]),
		"year not in it": workbook(t, "Annuaire-site", [][]string{{"No OFS", "District / Commune", "2025"}, {"5401", "Aigle", "68"}}),
		"no commune":     workbook(t, "Annuaire-site", rows[:4]),
		"no coefficient": workbook(t, "Annuaire-site", [][]string{rows[1], {"5401", "Aigle", "68", "n.d."}}),
	})
}

func TestGeneva(t *testing.T) {
	places := map[string]int{"CAROUGE": 6608, "GENEVE": 6621, "GRAND-SACONNEX": 6623, "VANDOEUVRES": 6642}
	rows := [][]string{
		{"Taux de centimes additionnels"},
		{"", "2025", "2026"},
		{"", "A10", "A10"},
		{"CAROUGE", "39", "40"},
		{"GENEVE", "45.49", "45.49"},
		{"GRAND-SACONNEX", "44", "44"},
		{"VANDOEUVRES", "29", "27"},
		{"Total avec Genève", "44.1", "44.2"},
	}
	want := "6608,4000,0,0,0,0\n6621,4549,0,0,0,0\n6623,4400,0,0,0,0\n6642,2700,0,0,0,0\n"
	if got := converted(t, Geneva, workbook(t, "Taux centimes add", rows), 2026, places); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	refused(t, Geneva, 2026, places, map[string][]byte{
		"year not in it":  workbook(t, "Taux centimes add", [][]string{{"", "2025"}, {"CAROUGE", "39"}}),
		"unknown commune": workbook(t, "Taux centimes add", append(slices.Clone(rows), []string{"ATLANTIS", "1", "1"})),
		"commune missing": workbook(t, "Taux centimes add", rows[:6]),
		"commune twice":   workbook(t, "Taux centimes add", append(slices.Clone(rows), rows[3])),
		"no centimes":     workbook(t, "Taux centimes add", [][]string{rows[1], {"CAROUGE", "39", "?"}}),
	})
}

// The directory writes names as the BFS does; the lists write them their own way.
func TestPlaces(t *testing.T) {
	directory := []byte("6608,GE,Carouge (GE)\n6621,GE,Genève\n6623,GE,Le Grand-Saconnex\n6642,GE,Vandoeuvres\n3271,SG,Buchs (SG)\n")
	places, err := placesOf(directory, "GE")
	if err != nil {
		t.Fatal(err)
	}
	for name, number := range map[string]int{"CAROUGE": 6608, "GENEVE": 6621, "GRAND-SACONNEX": 6623, "VANDOEUVRES": 6642} {
		if places[place(name, "GE")] != number {
			t.Errorf("%s: %d, want %d", name, places[place(name, "GE")], number)
		}
	}
	if place("Vandœuvres", "GE") != "VANDOEUVRES" || place(" Buchs (SG) ", "SG") != "BUCHS" || place("Buchs (AG)", "SG") != "BUCHS (AG)" {
		t.Error("place")
	}
	for name, in := range map[string]string{
		"none of the canton": "6608,GE,Carouge (GE)\n",
		"no number":          "x,SG,Buchs (SG)\n",
		"namesakes":          "1,SG,Buchs\n2,SG,Buchs (SG)\n",
		"not csv":            "a,b\n\"",
	} {
		if _, err := placesOf([]byte(in), "SG"); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

func TestAargau(t *testing.T) {
	places := map[string]int{"AARAU": 4001, "ABTWIL": 4221, "ARNI": 4061}
	list := `VERZEICHNIS DER GEMEINDE- UND KIRCHENSTEUERFÜSSE
für das Jahr 2026 (Steuerfuss Kanton 103 %)

Gemeinde                   Steuerfuss    Kirche    Kirche      Kirche      Kirche Kirche
                                        ev.-ref.   röm.-kt.   christ-kt.     1      2

Aarau                          96         15         19          25         20

Abtwil (AG)                   113         17         20          25

Arni (AG)                      83         14         13          20

Zusatzkirchen

Aarau             ref. Kirche Rohr
`
	// A further parish marks the municipality as varying.
	if got, want := converted(t, Aargau, []byte(list), 2026, places), "4001,9600,1500,1900,2500,1\n4061,8300,1400,1300,2000,0\n4221,11300,1700,2000,2500,0\n"; got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	refused(t, Aargau, 2026, places, map[string][]byte{
		"unknown municipality": []byte(list + "Atlantis                       96         15         19          25\n"),
		"municipality missing": []byte(strings.Replace(list, "Arni (AG)", "", 1)),
		"municipality twice":   []byte(list + "Aarau                          96         15         19          25\n"),
		"another year's list":  []byte(strings.Replace(list, "Jahr 2026", "Jahr 2025", 1)),
		"not the list":         []byte("some other text"),
	})
}

func TestStGallen(t *testing.T) {
	places := map[string]int{"ST. GALLEN": 3203, "WITTENBACH": 3204, "ALTSTATTEN": 3251, "PFAFERS": 3294}
	list := `Steuerfüsse der Gemeinden des Kantons St. Gallen im Jahr 2026

Die Kantonssteuer beträgt 105 Prozent.

Der Steuerfuss für Angehörige der christkatholischen Kirchgemeinde beträgt im ganzen
Kanton 24 Prozent.

Gemeinde                           Politische Gemeinde             Kirchgemeinde                   Steuerfuss

St. Gallen                              0.8        138             --              --               --             --
  St. Gallen Centrum (C)                  --       138            26               25             269          268
  St. Gallen Straubenzell (W)             --       138            26               26             269          269
Wittenbach                              0.8        119            25               25             249          249
                                                                                        3
Altstätten            0.8        107         19               28             231          240
  Lüchingen             --       107         21               28             233          240
Pfäfers               0.8        136         24               22             265          263
  Vättis                --       136         24               22             265          263
`
	// Given by its parts alone, a municipality takes the first part's figures; parts with other figures make it
	// vary, parts with the same do not.
	want := "3203,13800,2500,2600,2400,1\n3204,11900,2500,2500,2400,0\n3251,10700,2800,1900,2400,1\n3294,13600,2200,2400,2400,0\n"
	if got := converted(t, StGallen, []byte(list), 2026, places); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	title := strings.SplitN(list, "\n", 2)[0] + "\n"
	body := strings.SplitN(list, "Gemeinde ", 2)[1]
	refused(t, StGallen, 2026, places, map[string][]byte{
		"no remark on the Christ Catholics": []byte(title + "Gemeinde " + body),
		"another year's list":               []byte(strings.Replace(list, "Jahr 2026", "Jahr 2025", 1)),
		"no title":                          []byte(strings.TrimPrefix(list, title)),
		"unknown municipality":              []byte(list + "Atlantis              0.8        136         24               22             265          263\n"),
		"municipality missing":              []byte(strings.Replace(list, "Wittenbach", "", 1)),
		"a part first":                      []byte(strings.Replace(list, "St. Gallen                              0.8        138             --              --               --             --\n", "", 1)),
		"no parts where they are needed":    []byte(strings.Replace(list, "  St. Gallen Centrum (C)                  --       138            26               25             269          268\n  St. Gallen Straubenzell (W)             --       138            26               26             269          269\n", "", 1)),
		"no parts at the end":               []byte(list + "St. Gallen                              0.8        138             --              --               --             --\n"),
	})
}

func TestRun(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, content []byte) string {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, content, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	snap, series := write("snapshot.csv", []byte(snapshot)), write("series.csv", []byte(zurichSeries))
	centimes := write("centimes.xlsx", workbook(t, "Taux centimes add", [][]string{{"", "2026"}, {"CAROUGE", "40"}}))
	// Last year's files, which a run replaces.
	write("municipalities_2025-01-01.csv", []byte("old"))
	write("zh_2025.csv", []byte("old"))
	if err := run([]string{"-municipalities", snap, "-date", "2026-01-01", "-canton", "ZH", "-multipliers", series, "-year", "2026", "-out", dir}); err != nil {
		t.Fatal(err)
	}
	data := func() []string {
		t.Helper()
		found, err := filepath.Glob(filepath.Join(dir, "*_*.csv"))
		if err != nil {
			t.Fatal(err)
		}
		var names []string
		for _, f := range found {
			names = append(names, filepath.Base(f))
		}
		return names
	}
	if got := data(); !slices.Equal(got, []string{"municipalities_2026-01-01.csv", "zh_2026.csv"}) {
		t.Fatalf("files %v, want this year's alone", got)
	}
	for name, want := range map[string]string{"municipalities_2026-01-01.csv": "5,ZH,Aeugst am Albis\n", "zh_2026.csv": "5,9200,1400,1300,1400,0\n"} {
		got, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil || !strings.HasPrefix(string(got), want) {
			t.Errorf("%s: %q, err %v", name, got, err)
		}
	}
	for name, args := range map[string][]string{
		"no out":             {"-municipalities", snap, "-date", "2026-01-01"},
		"unknown flag":       {"-nope"},
		"no date":            {"-municipalities", snap, "-out", dir},
		"no year":            {"-canton", "ZH", "-multipliers", series, "-out", dir},
		"no canton":          {"-multipliers", series, "-year", "2026", "-out", dir},
		"no list":            {"-canton", "ZH", "-year", "2026", "-out", dir},
		"nothing to convert": {"-out", dir},
		"canton not in":      {"-canton", "XX", "-multipliers", series, "-year", "2026", "-out", dir},
		"missing snapshot":   {"-municipalities", filepath.Join(dir, "none.csv"), "-date", "2027-01-01", "-out", dir},
		"missing list":       {"-canton", "ZH", "-multipliers", filepath.Join(dir, "none.csv"), "-year", "2026", "-out", dir},
		"out is no folder":   {"-municipalities", snap, "-date", "2027-01-01", "-out", filepath.Join(dir, "none")},
		"bad list":           {"-canton", "ZH", "-multipliers", snap, "-year", "2027", "-out", dir},
		"bad snapshot":       {"-municipalities", series, "-date", "2027-01-01", "-out", dir},
		"none of the canton": {"-canton", "GE", "-multipliers", centimes, "-year", "2026", "-out", dir},
		// The snapshot converts, the multipliers have no such year: neither file is replaced.
		"one of two bad": {"-municipalities", snap, "-date", "2027-01-01", "-canton", "ZH", "-multipliers", series, "-year", "2027", "-out", dir},
	} {
		if err := run(args); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
	// A run that failed left what was there.
	if got := data(); !slices.Equal(got, []string{"municipalities_2026-01-01.csv", "zh_2026.csv"}) {
		t.Errorf("after failed runs: files %v", got)
	}
	// Two directories in the folder: which one is meant?
	write("municipalities_2024-01-01.csv", []byte("300,BE,Bern\n"))
	if err := run([]string{"-canton", "ZH", "-multipliers", series, "-year", "2026", "-out", dir}); err == nil {
		t.Error("two directories: want an error")
	}
}

// A canton whose list comes in several downloads takes them as label=path pairs.
func TestRunGathered(t *testing.T) {
	dir := t.TempDir()
	write := func(name string, content []byte) string {
		t.Helper()
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, content, 0o600); err != nil {
			t.Fatal(err)
		}
		return path
	}
	write("municipalities_2026-01-01.csv", []byte("2008,FR,Châtillon (FR)\n2053,FR,Belmont-Broye\n2055,FR,Cheyres-Châbles\n5,ZH,Aeugst am Albis\n20,ZH,Dorf\n"))
	communes := write("communes.xlsx", workbook(t, "Worksheet", [][]string{
		{"", "", "Statistiques 2026"},
		{"2053", "Belmont-Broye", "78.0"},
		{"2008", "Châtillon (FR)", "65.0"},
		{"2055", "Cheyres-Châbles", "70.0"},
	}))
	catholic := write("catholic.csv", []byte("\ufeffAnnée;Commune id;Coefficient impôt revenu\r\n2026;2053;8.5\r\n2026;2008;8.0\r\n"))
	reformed := write("reformed.csv", []byte("\ufeffAnnée;Commune id;Coefficient impôt revenu\r\n2026;2053;9.0\r\n"))
	if err := run([]string{"-canton", "FR", "-multipliers",
		"communes=" + communes + ",catholic=" + catholic + ",reformed=" + reformed, "-year", "2026", "-out", dir}); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "fr_2026.csv")); err != nil ||
		string(got) != "2008,6500,0,800,0,0\n2053,7800,900,850,0,0\n2055,7000,0,0,0,0\n" {
		t.Errorf("%q, err %v", got, err)
	}
	// Only a canton whose list comes in several files reads labels; for the others a plain path may hold "=".
	odd := filepath.Join(dir, "year=2026")
	if err := os.MkdirAll(odd, 0o700); err != nil {
		t.Fatal(err)
	}
	series := filepath.Join(odd, "series.csv")
	if err := os.WriteFile(series, []byte(zurichSeries), 0o600); err != nil {
		t.Fatal(err)
	}
	if err := run([]string{"-canton", "ZH", "-multipliers", series, "-year", "2026", "-out", dir}); err != nil {
		t.Errorf("a plain path holding \"=\": %v", err)
	}
	for name, args := range map[string][]string{
		"a bare path for a canton of several files": {"-canton", "FR", "-multipliers", communes, "-year", "2026", "-out", dir},
		"a label missing": {"-canton", "FR", "-multipliers",
			"communes=" + communes + ",catholic=" + catholic, "-year", "2026", "-out", dir},
	} {
		if err := run(args); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}

// A list without numbers is matched by name against the directory already in the folder.
func TestRunMatchesNamesAgainstTheDirectoryThere(t *testing.T) {
	dir := t.TempDir()
	list := filepath.Join(dir, "centimes.xlsx")
	for path, content := range map[string][]byte{
		filepath.Join(dir, "municipalities_2026-01-01.csv"): []byte("6608,GE,Carouge (GE)\n261,ZH,Zürich\n"),
		list: workbook(t, "Taux centimes add", [][]string{{"", "2026"}, {"CAROUGE", "40"}}),
	} {
		if err := os.WriteFile(path, content, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := run([]string{"-canton", "GE", "-multipliers", list, "-year", "2026", "-out", dir}); err != nil {
		t.Fatal(err)
	}
	if got, err := os.ReadFile(filepath.Join(dir, "ge_2026.csv")); err != nil || string(got) != "6608,4000,0,0,0,0\n" {
		t.Errorf("%q, err %v", got, err)
	}
}
