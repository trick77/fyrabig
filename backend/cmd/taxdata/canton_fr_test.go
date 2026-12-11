package main

import (
	"strings"
	"testing"
)

func TestFribourg(t *testing.T) {
	places := map[string]int{"BELMONT-BROYE": 2053, "CHATILLON": 2008, "CHEYRES-CHABLES": 2055}
	rows := func(stamp string, extra ...[]string) [][]string {
		out := [][]string{{"", "", stamp}, {"", "", ""}, {"", "", "Coefficients"}}
		out = append(out, [][]string{
			{"2053", "Belmont-Broye", "78.0"},
			{"2008", "Châtillon (FR)", "65.0"},
			{"2055", "Cheyres-Châbles", "70.0"},
		}...)
		return append(out, extra...)
	}
	catholic := "\ufeffAnnée;Commune id;Coefficient impôt revenu\r\n2026;2053;8.5\r\n2026;2008;8.0\r\n"
	reformed := "\ufeffAnnée;Commune id;Coefficient impôt revenu\r\n2026;2053;9.0\r\n"
	downloads := func(workbook, catholic, reformed []byte) map[string][]byte {
		return map[string][]byte{"communes": workbook, "catholic": catholic, "reformed": reformed}
	}
	list := downloads(workbook(t, "Worksheet", rows("Statistiques 2026")), []byte(catholic), []byte(reformed))
	// Cheyres-Châbles has no parish row and gets 0; the others' first rows give their figures.
	want := "2008,6500,0,800,0,0\n2053,7800,900,850,0,0\n2055,7000,0,0,0,0\n"
	lines, err := Fribourg(list, 2026, places)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(written(lines)); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}

	for name, downloads := range map[string]map[string][]byte{
		"another year in the workbook": { // the workbook says 2025
			"communes": workbook(t, "Worksheet", rows("Statistiques 2025")), "catholic": []byte(catholic),
			"reformed": []byte(reformed),
		},
		"a CSV row of another year": {
			"communes": workbook(t, "Worksheet", rows("Statistiques 2026")),
			"catholic": []byte(strings.Replace(catholic, "2026;2053", "2025;2053", 1)), "reformed": []byte(reformed),
		},
		"commune missing": {
			"communes": workbook(t, "Worksheet", rows("Statistiques 2026")), "catholic": []byte(catholic),
			"reformed": []byte(reformed),
		},
		"a number of another canton": {
			"communes": workbook(t, "Worksheet", rows("Statistiques 2026", []string{"1001", "Atlantis", "50.0"})),
			"catholic": []byte(catholic), "reformed": []byte(reformed),
		},
		"a label missing": {
			"communes": workbook(t, "Worksheet", rows("Statistiques 2026")), "catholic": []byte(catholic),
		},
	} {
		p := places
		if name == "commune missing" {
			p = map[string]int{"BELMONT-BROYE": 2053, "CHATILLON": 2008, "CHEYRES-CHABLES": 2055, "BILLENS-HENNENS": 2063}
		}
		if _, err := Fribourg(downloads, 2026, p); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
