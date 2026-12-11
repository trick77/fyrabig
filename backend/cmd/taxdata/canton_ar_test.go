package main

import (
	"strings"
	"testing"
)

func TestAppenzellOuter(t *testing.T) {
	places := map[string]int{"BUHLER": 3021, "SCHONENGRUND": 3003, "LUTZENBERG": 3033}
	const (
		title         = "Steuerfüsse 2026 natürliche Personen\n"
		state         = "Kantonaler Steuerfuss: 3.30 Einheiten\n"
		buehler       = "Bühler              3.70 Bühler            0.80 Teufen           0.46          7.80         7.46        7.00\n"
		schoenengrund = "Schönengrund        4.20 Schönengrund      0.60 St. Peterzell    0.71          8.10         8.21        7.50\n"
		lutzenberg    = "                                                Thal-Lutzenberg  0.74                       7.54\n" +
			"Lutzenberg          3.50 Thal-Lutzenberg   0.72                                7.52                     6.80\n" +
			"                                                Wienacht-Tobel   0.30                       7.10\n"
	)
	list := title + state + buehler + schoenengrund + lutzenberg
	// Lutzenberg's Catholic parish is split into Thal-Lutzenberg and Wienacht-Tobel: the first gives the figure,
	// the second makes it vary.
	want := "3003,42000,6000,7100,0,0\n3021,37000,8000,4600,0,0\n3033,35000,7200,7400,0,1\n"
	if got := converted(t, AppenzellOuter, []byte(list), 2026, places); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	refused(t, AppenzellOuter, 2026, places, map[string][]byte{
		"another year's list":   []byte(strings.Replace(list, "Steuerfüsse 2026", "Steuerfüsse 2025", 1)),
		"canton figure changed": []byte(strings.Replace(list, state, "Kantonaler Steuerfuss: 3.20 Einheiten\n", 1)),
		"a total that is off":   []byte(strings.Replace(list, "7.46", "7.45", 1)),
		"municipality missing":  []byte(strings.Replace(list, buehler, "", 1)),
		"unknown municipality": []byte(list +
			"Atlantis            3.70 Atlantis          0.80 Teufen           0.46          7.80         7.46        7.00\n"),
	})
}
