package main

import (
	"strings"
	"testing"
)

func TestSchaffhausen(t *testing.T) {
	places := map[string]int{"BARGEN": 2931, "BERINGEN": 2932, "SCHAFFHAUSEN": 2939, "STEIN AM RHEIN": 2964, "THAYNGEN": 2920}
	const (
		title        = "Steuerfüsse 2026\n"
		bargen       = "      Bargen                 102              102              12                    13           13.5\n"
		beringen     = "      Beringen                91              91           B12/G10 a)                15           13.5\n"
		schaffhausen = "      Schaffhausen            83              93          SH13/H13 b)                13           13.5\n"
		stein        = "                                                                           c)\n" +
			"      Stein am Rhein          95              95         St11.5/B12                  13           13.5\n"
		thayngen = "      Thayngen                92              92          T10/UR10 d)                13           13.5\n"
		kanton   = "      Kanton                  76              98\n"
	)
	list := title + bargen + beringen + schaffhausen + stein + thayngen + kanton
	// Beringen's and Stein's Reformed parishes are split into two parts of different rates; Schaffhausen's and
	// Thayngen's are equal, so they do not vary.
	want := "2920,9200,1000,1300,1350,0\n2931,10200,1200,1300,1350,0\n2932,9100,1200,1500,1350,1\n" +
		"2939,8300,1300,1300,1350,0\n2964,9500,1150,1300,1350,1\n"
	if got := converted(t, Schaffhausen, []byte(list), 2026, places); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	refused(t, Schaffhausen, 2026, places, map[string][]byte{
		"another year's list": []byte(strings.Replace(list, "Steuerfüsse 2026", "Steuerfüsse 2025", 1)),
		"canton figure changed": []byte(strings.Replace(list, kanton,
			"      Kanton                  75              98\n", 1)),
		"municipality missing": []byte(strings.Replace(list, bargen, "", 1)),
		"unknown municipality": []byte(list +
			"      Atlantis                80              80               11                    13           13.5\n"),
		"a Reformed cell neither a figure nor two parts": []byte(strings.Replace(list, bargen,
			"      Bargen                 102              102             A/B                    13           13.5\n", 1)),
	})
}
