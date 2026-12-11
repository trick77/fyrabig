package main

import (
	"strings"
	"testing"
)

func TestObwalden(t *testing.T) {
	places := map[string]int{"ENGELBERG": 1402, "SACHSELN": 1406, "SARNEN": 1407}
	head := "<tr><td>Gemeinde</td><td>Staatssteuer</td><td>Gemeindesteuern</td><td>kath. Kirchensteuer</td>" +
		"<td>ref. Kirchensteuer</td><td>Total katholisch</td><td>Total reformiert</td></tr>"
	row := func(name, state, municipality, catholic, reformed, totalCatholic, totalReformed string) string {
		return "<tr><td>" + name + "</td><td>" + state + "</td><td>" + municipality + "</td><td>" + catholic +
			"</td><td>" + reformed + "</td><td>" + totalCatholic + "</td><td>" + totalReformed + "</td></tr>"
	}
	const (
		first = "<p><strong>Steuerperiode 2026</strong></p><table>"
		last  = "</table><p><strong>Steuerperiode 2025</strong></p><table>"
	)
	sarnen := row("Sarnen", "3.15 + 0.10 ²", "3.76 + 0.10 ¹", "0.54", "0.54", "7.65", "7.65")
	sachseln := row("Sachseln", "3.15 + 0.10 ²", "4.45 + 0.25 ³", "0.68", "0.54", "8.63", "8.49")
	engelberg := row("Engelberg", "3.15 + 0.10 ²", "4.85 - 0.20 &#8308;", "&nbsp;", "&nbsp;", "7.90", "7.90")
	// The 2025 table after the next heading is of another year and stays out, though its totals are off.
	old := row("Sarnen", "3.15", "9.99", "0.01", "0.01", "99.99", "99.99")
	page := func(rows ...string) string {
		return first + head + strings.Join(rows, "") + last + head + old + "</table>"
	}
	// The state's 3.15 plus 0.10, the municipalities' and the parishes' sums; Engelberg levies no church tax.
	want := "1402,46500,0,0,0,0\n1406,47000,5400,6800,0,0\n1407,38600,5400,5400,0,0\n"
	if got := converted(t, Obwalden, []byte(page(sarnen, sachseln, engelberg)), 2026, places); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	refused(t, Obwalden, 2026, places, map[string][]byte{
		"no table of the year": []byte(last + head + old + "</table>"),
		"a total that is off": []byte(page(sarnen, sachseln,
			strings.Replace(engelberg, "7.90", "7.91", 1))),
		"state not 3.25": []byte(page(
			strings.Replace(sarnen, "3.15 + 0.10 ²", "3.15 + 0.20 ²", 1), sachseln, engelberg)),
		"municipality missing": []byte(page(sachseln, engelberg)),
		"unknown municipality": []byte(page(sarnen, sachseln, engelberg,
			row("Atlantis", "3.15 + 0.10 ²", "4.00", "0.50", "0.50", "7.75", "7.75"))),
	})
}
