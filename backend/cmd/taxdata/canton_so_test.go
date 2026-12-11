package main

import (
	"strings"
	"testing"
)

func TestSolothurn(t *testing.T) {
	places := map[string]int{
		"MUMLISWIL-RAMISWIL": 2428, "WELSCHENROHR-GANSBRUNNEN": 2430, "DORNACH": 2473,
		"AESCHI": 2511, "BALM BEI GUNSBERG": 2541, "SOLOTHURN": 2601,
	}
	right := func(s string) string { return strings.Repeat(" ", 58) + s }
	municipalities := strings.Join([]string{
		"2.1.1 Tabelle: Steuerfüsse natürliche Personen",
		"Gemeinde                  2025    2026                    Gemeinde             2025    2026",
		"Solothurn                  107     112      +             Aeschi                120    130      +",
		"Balm bei Günsberg          100     100",
		"Mümliswil-Ramiswil        125     125",
		"Bezirk Solothurn          107.0   112.0     +",
		right("Welschenrohr-"),
		right("124 124"),
		right("Gänsbrunnen"),
		right("Halten 120 *"),
		right("Dornach 88 88**"),
		"2.2 Juristische Personen",
	}, "\n")
	churches := strings.Join([]string{
		"4.4 Tabelle: Steuerbezug der Kirchgemeinden",
		" Bezirk                         2025      2026     ände-         2025      2026        ände-   2025   2026    ände-",
		" Solothurn 1)                     21        21                        16    16                  19      19",
		" Balm bei Günsberg                18        18                        16    16                  19      19",
		" Bezirk Lebern                   17.2      17.2                   15.5     15.5                19.0    19.0",
		"Bezirk                  2025   2026   ände-       2025       2026   ände-   2025   2026    ände-",
		" Aeschi                   15     15                      15    15             19      19",
		" Mümliswil-Ramiswil                                      18    18             18      18",
		" Mümliswil (Ortsteil)    18     18",
		" Ramiswil (Ortsteil)     22     22",
		"Welschenrohr-",
		"                         21     21                      18    18             18      18",
		"Gänsbrunnen",
		"Bezirk Thal             20.6   20.2     -          18.0      18.0           18.0    18.0",
		" Bezirk                      2025    2026     ände-       2025       2026   ände-",
		" Dornach                       17      17                       15    15",
		" Kein Bezug",
		"4.5 Zuordnung der Einwohnergemeinden auf die Kirchgemeinden",
	}, "\n")
	list := municipalities + "\n" + churches
	// Dornach takes the government's 92; Mümliswil-Ramiswil's first part gives 18 and its second makes it vary;
	// Solothurn's footnote makes it vary; Dornach's district has no Christ Catholic tax.
	want := "2428,12500,1800,1800,1800,1\n2430,12400,1800,2100,1800,0\n2473,9200,1500,1700,0,0\n" +
		"2511,13000,1500,1500,1900,0\n2541,10000,1600,1800,1900,0\n2601,11200,1600,2100,1900,1\n"
	lines, err := Solothurn([]byte(list), 2026, places)
	if err != nil {
		t.Fatal(err)
	}
	if got := string(written(lines)); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	for name, text := range map[string]string{
		"another year":                  "2.1.1 Tabelle: Steuerfüsse natürliche Personen\n" + list,
		"a \"**\" row without a figure": strings.Replace(list, right("Dornach 88 88**"), right("Atlantis 88 88**"), 1),
		"municipality missing":          strings.Replace(list, "Balm bei Günsberg          100     100\n", "", 1),
		"unknown municipality":          strings.Replace(list, "Balm bei Günsberg          100     100", "Atlantis 100 100", 1),
		"no row in table 4.4":           strings.Replace(list, " Aeschi                   15     15                      15    15             19      19\n", "", 1),
	} {
		year := 2026
		if name == "another year" {
			year = 2025
		}
		if _, err := Solothurn([]byte(text), year, places); err == nil {
			t.Errorf("%s: want an error", name)
		}
	}
}
