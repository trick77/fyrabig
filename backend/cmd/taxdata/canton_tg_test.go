package main

import (
	"strings"
	"testing"
)

func TestThurgau(t *testing.T) {
	places := map[string]int{"AFFELTRANGEN": 4711, "AMRISWIL": 4461, "BICHELSEE-BALTERSWIL": 4721, "BIRWINKEN": 4901}
	head := "bfs_nr_gemeinde;gemeinde_name;jahr;gesamtsteuerfuss_evang;gesamtsteuerfuss_kath;gesamtsteuerfuss_konfessionslos;gesamtsteuerfuss_jp"
	rows := []string{
		"4711;Affeltrangen;2026;286;284;260;285.1",
		"4461;Amriswil;2026;291;291;269;291.0",
		"4721;Bichelsee-Balterswil;2026;284;283;259;283.4",
		"4901;Birwinken;2026;288;285;261;287.2",
		"4711;Affeltrangen;2025;286;284;260;285.1",
		"4461;Amriswil;2025;289;289;267;289.0",
		"4721;Bichelsee-Balterswil;2025;284;283;259;283.4",
		"4901;Birwinken;2025;288;285;261;287.2",
	}
	list := "\ufeff" + head + "\r\n" + strings.Join(rows, "\r\n") + "\r\n"
	// The totals include the canton's 109 percent: Affeltrangen keeps 151 for the municipality, the Reformed parish
	// 26 and the Catholic 24; the rows of 2025 are of another year and stay out.
	want := "4461,16000,2200,2200,0,0\n4711,15100,2600,2400,0,0\n4721,15000,2500,2400,0,0\n4901,15200,2700,2400,0,0\n"
	if got := converted(t, Thurgau, []byte(list), 2026, places); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	lastYear := head + "\r\n" + strings.Join(rows[4:], "\r\n") + "\r\n"
	refused(t, Thurgau, 2026, places, map[string][]byte{
		"no row of the year":      []byte(lastYear),
		"municipality missing":    []byte(strings.Replace(list, rows[2]+"\r\n", "", 1)),
		"unknown BFS number":      []byte(list + "9999;Atlantis;2026;286;284;260;285.1\r\n"),
		"a column missing":        []byte(strings.Replace(list, "gesamtsteuerfuss_kath", "kath", 1)),
		"a total below the state": []byte(strings.Replace(list, rows[0], "4711;Affeltrangen;2026;286;284;100;285.1", 1)),
	})
	// 2025 is not in thurgauState.
	refused(t, Thurgau, 2025, places, map[string][]byte{"no state multiplier": []byte(list)})
}
