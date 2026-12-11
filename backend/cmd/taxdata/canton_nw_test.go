package main

import (
	"strings"
	"testing"
)

func TestNidwalden(t *testing.T) {
	places := map[string]int{"BECKENRIED": 1501, "BUOCHS": 1502, "ENNETBURGEN": 1505}
	const (
		title       = "                             Steuerfüsse 2026 (natürliche Personen)\n"
		beckenried  = "Beckenried                     4.75      4.66     4.40          2.66   0.05     1.79    0.00      0.35    0.00       0.26   0.00\n"
		buochs      = "Buochs                         4.96      4.84     4.58          2.66   0.05     2.17    0.20      0.38    0.00       0.26   0.00\n"
		ennetbürgen = "Ennetbürgen                    4.47      4.37     4.11          2.66   0.05     1.50    0.00      0.36    0.00       0.26   0.00\n"
		obbürgen    = " Obbürgen                      4.51      4.37     4.11          2.66   0.05     1.50    0.00      0.40    0.00       0.26   0.00\n"
	)
	list := title + beckenried + buochs + ennetbürgen + obbürgen
	// Buochs's municipality takes a rebate of 0.20; Obbürgen's chapel parish differs from Ennetbürgen's Catholic one.
	want := "1501,17900,2600,3500,0,0\n1502,19700,2600,3800,0,0\n1505,15000,2600,3600,0,1\n"
	if got := converted(t, Nidwalden, []byte(list), 2026, places); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	refused(t, Nidwalden, 2026, places, map[string][]byte{
		"another year's list":  []byte(strings.Replace(list, "Steuerfüsse 2026", "Steuerfüsse 2025", 1)),
		"a total that is off":  []byte(strings.Replace(list, "4.75", "4.76", 1)),
		"canton's net changed": []byte(strings.Replace(list, "2.66   0.05     1.79", "2.67   0.05     1.79", 1)),
		"municipality missing": []byte(strings.Replace(list, beckenried, "", 1)),
		"unknown municipality": []byte(list +
			"Atlantis                       5.00      4.87     4.61          2.66   0.05     2.00    0.00      0.39    0.00       0.26   0.00\n"),
		"a part before any municipality": []byte(title + obbürgen + beckenried + buochs + ennetbürgen),
	})
}
