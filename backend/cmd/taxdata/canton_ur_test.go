package main

import (
	"strings"
	"testing"
)

func TestUri(t *testing.T) {
	places := map[string]int{"ALTDORF": 1201, "ANDERMATT": 1202, "GURTNELLEN": 1209, "SEEDORF": 1214, "SILENEN": 1216}
	const (
		title      = "Steuersätze 2026 für die Kantons- und Gemeindesteuern der natürlichen Personen\n"
		altdorf    = "Altdorf                100          7.100           1.000         95        6.745          0.950       82          0.820           0.246       14.665           2.196\n"
		andermatt  = "Andermatt              100          7.100           1.000         99        7.029          0.990      100          1.000           0.300       15.129           2.290\n"
		gurtnellen = "Gurtnellen1            100          7.100           1.000       110         7.810          1.100      133          1.330           0.399       16.240           2.499\n"
		seedorf    = "Seedorf2               100          7.100           1.000        95         6.745          0.950      100          1.000           0.300       14.845           2.250\n"
		silenen    = "Silenen3               100          7.100           1.000       105         7.455          1.050      130          1.300           0.390       15.855           2.440\n"
		reformed   = "Evangelisch-reformierte Landeskirche Uri                                                              115          1.150           0.345\n"
		parts      = "1\n  Wyler                                                                                               133          1.330           0.399\n" +
			"2\n  Bauen                                                                                               100          1.000           0.300\n" +
			"3\n  Amsteg                                                                                              140          1.400           0.420\n" +
			"3\n  Bristen                                                                                             178          1.780           0.534\n"
	)
	list := title + "\n" + altdorf + andermatt + gurtnellen + seedorf + silenen + "\n" + reformed + parts
	// The Catholic parish of Silenen is split into Amsteg and Bristen, whose multipliers differ from the
	// municipality's; those of Gurtnellen (Wyler) and Seedorf (Bauen) are the same as theirs.
	want := "1201,9500,11500,8200,0,0\n1202,9900,11500,10000,0,0\n1209,11000,11500,13300,0,0\n" +
		"1214,9500,11500,10000,0,0\n1216,10500,11500,13000,0,1\n"
	if got := converted(t, Ur, []byte(list), 2026, places); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	refused(t, Ur, 2026, places, map[string][]byte{
		"another year's list":  []byte(strings.Replace(list, "Steuersätze 2026", "Steuersätze 2025", 1)),
		"canton not 100":       []byte(strings.Replace(list, altdorf, strings.Replace(altdorf, "100", "101", 1), 1)),
		"no Reformed church":   []byte(strings.Replace(list, reformed, "", 1)),
		"municipality missing": []byte(strings.Replace(list, seedorf, "", 1)),
		"unknown municipality": []byte(list +
			"Atlantis               100          7.100           1.000         95         6.745          0.950       82          0.820           0.246       14.665           2.196\n"),
	})
}
