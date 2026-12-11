package main

import (
	"strings"
	"testing"
)

func TestGrisons(t *testing.T) {
	places := map[string]int{"ANDEER": 3701, "BRUSIO": 3551, "CHUR": 3901, "DAVOS": 3851}
	const (
		title     = "Gemeindesteuerfüsse 2026                                                             Kantonssteuerfuss 92 %\n"
		header    = " PLZ   Nr.                 Gemeinde                  steuerfuss   Kirche     Kirche      Kirche\n"
		andeer    = "7440 504 Andeer                                          90        17         3.5         16         1.5          1.5\n"
		brusio    = "7743 520 Brusio                                          85        17         3.5         15\n"
		chur      = "7001 533 Chur                                            88        11         3.5          9         0.5           2\n"
		arasch    = "         Araschgen/Tschiertschen-Praden                  88       20.5         3.5          9        0.5            2\n"
		maladers  = "         Maladers                                        88        11         3.5         17         0.5            2\n"
		davos     = "7270 539 Davos Platz/Dischma/Clavadel                    95        13         3.5         13         1.3           2\n"
		davosPart = "         Dorf/Wolfgang/Laret                             95        11         3.5         13         1.3           2\n"
	)
	list := title + header + andeer + brusio + chur + arasch + header + maladers + davos + davosPart
	// Chur's fractions differ in both church rates, Davos's in the Reformed one; the alias maps Davos's main row.
	want := "3551,8500,2050,1500,0,0\n3701,9000,2050,1600,0,0\n3851,9500,1650,1300,0,1\n3901,8800,1450,900,0,1\n"
	if got := converted(t, Grisons, []byte(list), 2026, places); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	refused(t, Grisons, 2026, places, map[string][]byte{
		"another year's list":   []byte(strings.Replace(list, "Gemeindesteuerfüsse 2026", "Gemeindesteuerfüsse 2025", 1)),
		"canton figure changed": []byte(strings.Replace(list, "Kantonssteuerfuss 92 %", "Kantonssteuerfuss 91 %", 1)),
		"a fraction with another multiplier": []byte(strings.Replace(list, maladers,
			strings.Replace(maladers, "88", "89", 1), 1)),
		"municipality missing": []byte(strings.Replace(list, andeer, "", 1)),
		"unknown municipality": []byte(list +
			"7402 999 Atlantis                                        84       15.5         3.5         11         0.6           2\n"),
	})
}
