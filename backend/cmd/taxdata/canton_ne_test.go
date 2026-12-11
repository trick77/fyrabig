package main

import (
	"strings"
	"testing"
)

func TestNeuchatel(t *testing.T) {
	places := map[string]int{"CORNAUX": 6451, "NEUCHATEL": 6458}
	const (
		first     = "<table><tr><th>No</th><th>\u200bCommune</th><th>2026</th><th>\u200b2025</th><th>\u200b2024</th></tr>"
		state     = "<tr><td>*</td><td>État</td><td>124</td><td>124</td><td>125</td></tr>"
		gone      = "<tr><td>2</td><td>Hauterive</td><td>Voir sous 79&nbsp; Laténa</td><td>Voir sous 79&nbsp; Laténa</td><td>70</td></tr>"
		cornaux   = "<tr><td>6</td><td>Cornaux</td><td>\u200b74</td><td>74</td><td>74</td></tr>"
		neuchatel = "<tr><td>77</td><td>Neuchâtel</td><td>65</td><td>65</td><td>65</td></tr>"
		second    = "</table><table><tr><th>No</th><th>Commune</th><th>2023</th><th>2022</th><th>2021</th></tr>" +
			"<tr><td>*</td><td>État</td><td>999</td><td>999</td><td>999</td></tr>" +
			"<tr><td>6</td><td>Cornaux</td><td>999</td><td>999</td><td>999</td></tr></table>"
	)
	list := first + state + gone + cornaux + neuchatel + second
	// The second table's figures are of another period and stay out.
	want := "6451,7400,0,0,0,0\n6458,6500,0,0,0,0\n"
	if got := converted(t, Neuchatel, []byte(list), 2026, places); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	refused(t, Neuchatel, 2026, places, map[string][]byte{
		"État changed":    []byte(strings.Replace(list, state, strings.Replace(state, "124", "123", 1), 1)),
		"commune missing": []byte(strings.Replace(list, cornaux, "", 1)),
		"unknown commune": []byte(strings.Replace(list, neuchatel, neuchatel+"<tr><td>99</td><td>Atlantis</td><td>80</td><td>80</td><td>80</td></tr>", 1)),
		"a garbage cell":  []byte(strings.Replace(list, cornaux, strings.Replace(cornaux, "74</td><td>74</td><td>74", "x</td><td>74</td><td>74", 1), 1)),
	})
	refused(t, Neuchatel, 2020, places, map[string][]byte{"year not in a header": []byte(list)})
}
