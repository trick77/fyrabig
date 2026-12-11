package main

import (
	"strings"
	"testing"
)

func TestGlarus(t *testing.T) {
	places := map[string]int{"GLARUS NORD": 1630, "GLARUS SUD": 1631, "GLARUS": 1632}
	const (
		title     = "Gemeinde- und Kirchensteuer 2026\n"
		north     = "Glarus Nord\n"
		glarus    = "Glarus  ohne Bausteuer\n"
		south     = "Glarus Süd  ohne Bausteuer\n"
		figures   = "Kantonssteuer 58%\nBausteuer Kanton 1.7%\n"
		northRows = "Mühlehorn                   60            3.0          8             69              8                31\n" +
			"Bilten                      60            3.0          8             44              7                56\n"
		glarusRows = "Netstal                           61                  8.5            48              8                52\n" +
			"Glarus                            61                  7.5            53              8                47\n"
		southRows = "Mitlödi                           63                  11             57             11                43\n" +
			"Engi                              63                  12             77             11                23\n"
	)
	list := title + north + northRows + glarus + glarusRows + south + southRows + figures
	// Glarus Nord's villages give 60 plus 3.0, Glarus and Glarus Süd 61 and 63 without a building tax. The parish
	// figures are those of Mühlehorn, the village Glarus and Mitlödi; another village that differs makes it vary.
	want := "1630,6300,800,800,0,1\n1631,6300,1100,1100,0,1\n1632,6100,750,800,0,1\n"
	if got := converted(t, Glarus, []byte(list), 2026, places); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	refused(t, Glarus, 2026, places, map[string][]byte{
		"another year's list": []byte(strings.Replace(list, "Kirchensteuer 2026", "Kirchensteuer 2025", 1)),
		"canton's figures changed": []byte(strings.Replace(list, figures,
			"Kantonssteuer 57%\nBausteuer Kanton 1.7%\n", 1)),
		"another Gemeindesteuer in the block": []byte(strings.Replace(list, "Bilten                      60",
			"Bilten                      61", 1)),
		"a block missing":    []byte(strings.Replace(list, glarus, "", 1)),
		"unknown block name": []byte(strings.Replace(list, north, "Atlantis\n", 1)),
		"a village before any block": []byte(strings.Replace(list, north,
			"Mühlehorn                   60            3.0          8             69              8                31\n"+north, 1)),
	})
}
