package main

import (
	"strings"
	"testing"
)

func TestJura(t *testing.T) {
	places := map[string]int{"BOECOURT": 6702, "VAL TERBI": 6730, "MURIAUX": 6753}
	const (
		title = "QUOTITES D'IMPOT DES COMMUNES ET TAUX IMPOTS 2026\n"
		state = "                                   l'Etat:      immobilière\n" +
			"                                   2,85                       Taux         Taux réf.      Taux      Part cath.    Part réf.\n"
		boecourt     = " 102    Boécourt                      2.00         1.00       8.00            8.10        8.01         89.11        10.89\n"
		corban       = " 105    Val Terbi (Corban)            2.20         1.20       10.50           8.10        8.01         86.55        13.45\n"
		montsevelier = " 118    Val Terbi (Montsevelier)      2.20         1.20       9.70            8.10        8.01         86.55        13.45\n"
		valTerbi     = " 128    Val Terbi                     2.20         1.20       6.50            8.10        8.01         86.55        13.45\n"
		muriaux      = " 213    Muriaux                       1.60         1.50       8.00            8.10        8.01         78.16        21.84\n" +
			"       Muriaux (Cer. Veus./ Le\n" +
			" 214                                1.60         1.50       8.70           8.10         8.01         78.16        21.84\n" +
			"       Peu.)\n"
	)
	list := title + state + boecourt + corban + montsevelier + valTerbi + muriaux
	// Val Terbi's bare row is last and gives the figures, its parts differ; so does Muriaux's wrapped part.
	want := "6702,20000,810,800,0,0\n6730,22000,810,650,0,1\n6753,16000,810,800,0,1\n"
	if got := converted(t, Jura, []byte(list), 2026, places); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	refused(t, Jura, 2026, places, map[string][]byte{
		"another year's list":     []byte(strings.Replace(list, "IMPOTS 2026", "IMPOTS 2025", 1)),
		"state's quotity changed": []byte(strings.Replace(list, "2,85", "2,90", 1)),
		"a merged commune with two quotités": []byte(strings.Replace(list, montsevelier,
			strings.Replace(montsevelier, "2.20", "2.25", 1), 1)),
		"commune missing": []byte(strings.Replace(list, boecourt, "", 1)),
		"unknown commune": []byte(list + " 999    Atlantis                      2.00         1.00       8.00            8.10        8.01         89.11        10.89\n"),
	})
}
