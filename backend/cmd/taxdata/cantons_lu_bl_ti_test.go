package main

import (
	"strings"
	"testing"
)

func TestLucerne(t *testing.T) {
	places := map[string]int{"ADLIGENSWIL": 1051, "HERGISWIL BEI WILLISAU": 1135, "LUZERN": 1061, "MEGGEN": 1063}
	list := `Dienststelle Steuern

Steuereinheiten 2026                             Staat / Einwohner- und Kirchgemeinde

Staatssteuer:          1.45 Einheiten            alphabetische Reihenfolge nach Gemeinden

Gemeinde                   Einwohner- römisch-katholische             evangelisch-reformierte                   Total Einheiten     Total Einheiten      Total Einheiten          Total Einheiten
                                                                                                                röm. kath. Kirche   evang. Ref. Kirche   0.31 chr. kath. Kirche   ohne Kirche

                                                                                                                          3.52                3.55                 3.61                     3.30
Adligenswil                    1.85      0.22                          0.25    Meggen-Adligenswil-Udligenswil
                                                                                                                (1.45 + 1.85 + 0.22) (1.45 + 1.85 + 0.25) (1.45 + 1.85 + 0.31)         (1.45 + 1.85)
Hergiswil                      2.00       0.45                          0.35   Willisau                                   3.90                3.80                 3.76                     3.45
Luzern                         1.45       0.23                          0.25   Luzern                                     3.13                3.15                 3.21                     2.90
Meggen                         0.90     0.1445                          0.25   Meggen-Adligenswil-Udligenswil           2.4945                2.60                 2.66                     2.35
`
	// The totals of the first row stand on the line above it: there is nothing to check them against.
	want := "1051,18500,2500,2200,3100,0\n1061,14500,2500,2300,3100,0\n1063,9000,2500,1445,3100,0\n1135,20000,3500,4500,3100,0\n"
	if got := converted(t, Lucerne, []byte(list), 2026, places); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	// A parish of another name before the Reformed figure.
	parish := strings.Replace(list, "Luzern                         1.45       0.23  ", "Luzern                         1.45       0.23  Root", 1)
	if got := converted(t, Lucerne, []byte(parish), 2026, places); got != want {
		t.Errorf("with the Catholic parish named: got\n%swant\n%s", got, want)
	}
	refused(t, Lucerne, 2026, places, map[string][]byte{
		"another year's list":  []byte(strings.Replace(list, "Steuereinheiten 2026", "Steuereinheiten 2025", 1)),
		"no canton":            []byte(strings.Replace(list, "Staatssteuer:", "Staat:", 1)),
		"no Christ Catholics":  []byte(strings.Replace(list, "0.31 chr. kath.", "chr. kath.", 1)),
		"a total that is off":  []byte(strings.Replace(list, "3.13", "3.14", 1)),
		"municipality missing": []byte(strings.Replace(list, "Meggen         ", "", 1)),
		"unknown municipality": []byte(list + "Atlantis                       0.90       0.25                          0.25   Luzern\n"),
		// Without the Reformed parish's name, a total must not pass for its units.
		"no Reformed parish": []byte(strings.Replace(list, "0.25   Luzern                                     3.13                3.15                 3.21                     2.90",
			"0.25   3.13 3.15", 1)),
	})
}

func TestBaselLand(t *testing.T) {
	places := map[string]int{"AESCH": 2761, "BURG IM LEIMENTAL": 2783, "LIESTAL": 2829}
	header := `<tr><td>Bezirk,</td><td colspan=3>Natürliche Personen</td><td>&nbsp;</td><td>&nbsp;</td><td colspan=2>Juristische Personen</td>
<td><span>  </span>R` + "\xf6" + `m.-kath.</td><td colspan=2>Evang.-ref. Kirche</td><td colspan=2>Christ.kath. Kirche</td><td>&nbsp;</td></tr>
<tr><td>Gemeinde</td><td colspan=3>Einkommen, Verm` + "\xf6" + `gen<font><sup>2</sup></font></td><td></td><td></td><td>Ertrag</td><td>Kapital</td>
<td>Kirche<font><sup>2</sup></font></td><td>Einkommen</td><td>Verm` + "\xf6" + `gen</td><td>Einkommen</td><td>Verm` + "\xf6" + `gen</td><td>Kinderabzug</td></tr>
<tr><td>&nbsp;</td><td>2022</td><td>2023</td><td>2024</td><td>2025</td><td>2026</td><td>2026</td><td>2026</td><td>2026</td><td>2026</td><td>2026</td><td>2026</td><td>2026</td><td>2026</td></tr>
`
	row := func(name, own, catholic string) string {
		return "<tr><td>" + name + "</td><td>1,00</td><td>1,00</td><td>1,00</td><td>1,00</td><td>" + own +
			"</td><td>55,00</td><td>55,00</td><td>" + catholic + "</td><td>0,70</td><td>0,07</td><td>0,80</td><td>0,08</td><td>60,00</td></tr>\n"
	}
	page := "<html><table><tr><td colspan=14>Steuerf\xfcsse 2022 bis 2026</td></tr>\n" + header +
		row("Ganzer Kanton", "59,41", "8,04") + row("Bez. Arlesheim", "53,50", "7,82") + row("Aesch", "56,00", "8,20") +
		header + row("Burg i.L.", "68,00", "5,00") + row("Liestal", "65,00", "6,75") +
		"<tr><td>1 Als Durchschnitt …</td></tr></table></html>"
	want := "2761,5600,0,820,0,0\n2783,6800,0,500,0,0\n2829,6500,0,675,0,0\n"
	if got := converted(t, BaselLand, []byte(page), 2026, places); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	refused(t, BaselLand, 2026, places, map[string][]byte{
		"another year's list":   []byte(strings.ReplaceAll(page, "2026", "2025")),
		"no header":             []byte(strings.ReplaceAll(page, "Gemeinde", "Ort")),
		"church column moved":   []byte(strings.ReplaceAll(page, "R\xf6m.-kath.", "Evang.")),
		"municipality missing":  []byte(strings.Replace(page, row("Aesch", "56,00", "8,20"), "", 1)),
		"unknown municipality":  []byte(strings.Replace(page, "Aesch", "Atlantis", 1)),
		"no church figure":      []byte(strings.Replace(page, "8,20", "x", 1)),
		"church column missing": []byte(strings.ReplaceAll(page, "<td>Kirche<font>", "<td>Steuer<font>")),
	})
}

func TestTicino(t *testing.T) {
	places := map[string]int{"ACQUAROSSA": 5048, "BOSCO/GURIN": 5304, "BRIONE SOPRA MINUSIO": 5096}
	cell := func(pf, pg string) string {
		return "<td>\n " + pf + "\n <br />" + pg + "\n</td>"
	}
	municipality := func(name, pf string) string {
		return "<tr><td>" + name + `</td><td><a title="Persone fisiche">(PF)</a><br /><a>(PG)</a></td>` +
			cell("90", "90") + cell(pf, "95") + "</tr>\n"
	}
	page := `<table class="moltiplicatore-table"><thead><tr><th>Moltiplicatori d'imposta (in %)</th><th></th><th>2025</th><th>2026</th></tr></thead><tbody>` +
		municipality("ACQUAROSSA", "95") + municipality("BOSCO GURIN", "70") + municipality("BRIONE S/MINUSIO", "77") +
		"</tbody></table>"
	want := "5048,9500,0,0,0,0\n5096,7700,0,0,0,0\n5304,7000,0,0,0,0\n"
	if got := converted(t, Ticino, []byte(page), 2026, places); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	refused(t, Ticino, 2026, places, map[string][]byte{
		"another year's list":  []byte(strings.Replace(page, "<th>2026</th>", "<th>2024</th>", 1)),
		"no header":            []byte(strings.Replace(page, "Moltiplicatori", "Tassi", 1)),
		"municipality missing": []byte(strings.Replace(page, municipality("ACQUAROSSA", "95"), "", 1)),
		"unknown municipality": []byte(strings.Replace(page, "ACQUAROSSA", "ATLANTIDE", 1)),
		"one figure":           []byte(strings.Replace(page, cell("77", "95"), "<td>77</td>", 1)),
		"no figure":            []byte(strings.Replace(page, cell("77", "95"), cell("x", "95"), 1)),
	})
}

func TestHTMLHelpers(t *testing.T) {
	rows := rowsOf(`<table><TR><th colspan="2">a &amp; b</th><td>c<br>d</td></TR><tr><td>&nbsp;</td></tr></table>`)
	if len(rows) != 2 || strings.Join(rows[0], "|") != "a & b|a & b|c/d" || rows[1][0] != "" {
		t.Errorf("rows: %q", rows)
	}
	if got := fromWindows1252([]byte("Steuerf\xfcsse \x96 \x80 \x81")); got != "Steuerfüsse – € �" {
		t.Errorf("windows-1252: %q", got)
	}
}
