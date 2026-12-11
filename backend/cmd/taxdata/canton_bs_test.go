package main

import (
	"strings"
	"testing"
)

func TestBaselCity(t *testing.T) {
	places := map[string]int{"BASEL": 2701, "BETTINGEN": 2702, "RIEHEN": 2703}
	const (
		head      = "         Steuerfaktoren                                                                                          Wert             2026     2025     2024\n"
		canton    = "         Kantonaler Steuerfuss für Einkommenssteuer                                                              Prozent         100.00   100.00   100.00\n"
		share     = "         Steuerschlüssel für Einkommenssteuer (Kantonsanteil)                                                    Prozent          50.00    50.00    55.00\n"
		bettingen = "         Steuerfuss für Einkommenssteuer Einwohnergemeinde Bettingen                                             Prozent          37.50    37.50    39.00\n"
		riehen    = "         Steuerfuss für Einkommenssteuer Einwohnergemeinde Riehen                                                Prozent          40.00    40.00    40.00\n"
		// The rows of the wealth and the property gains tax must not be taken.
		other = "         Steuerschlüssel für Vermögenssteuer (Kantonsanteil)                                                     Prozent          50.00    50.00    55.00\n" +
			"         Steuerfuss für Vermögenssteuer Einwohnergemeinde Bettingen                                              Prozent          36.50    36.50    40.00\n" +
			"         Steuerfuss für Vermögenssteuer Einwohnergemeinde Riehen                                                 Prozent          46.00    46.00    47.00\n" +
			"         Steuerschlüssel für Grundstückgewinnsteuer (Kantonsanteil)                                              Prozent          50.00    50.00    55.00\n" +
			"         Steuerfuss für Grundstückgewinnsteuer Einwohnergemeinde Bettingen                                       Prozent          40.00    40.00    40.00\n" +
			"         Steuerfuss für Grundstückgewinnsteuer Einwohnergemeinde Riehen                                          Prozent          50.00    50.00    45.00\n"
	)
	text := func(cantonRow, shareRow string, communes ...string) string {
		return head + cantonRow + shareRow + strings.Join(communes, "") + other
	}
	list := text(canton, share, bettingen, riehen)
	// The city of Basel levies nothing; the municipalities' figures are those of Riehen and Bettingen.
	want := "2701,0,0,0,0,0\n2702,3750,0,0,0,0\n2703,4000,0,0,0,0\n"
	if got := converted(t, BaselCity, []byte(list), 2026, places); got != want {
		t.Errorf("got\n%swant\n%s", got, want)
	}
	refused(t, BaselCity, 2026, places, map[string][]byte{
		"share not 50":         []byte(text(canton, strings.Replace(share, "50.00", "49.00", 1), bettingen, riehen)),
		"canton not 100":       []byte(text(strings.Replace(canton, "100.00", "99.00", 1), share, bettingen, riehen)),
		"Riehen's row missing": []byte(text(canton, share, bettingen)),
		"unknown municipality": []byte(text(canton, share, bettingen, riehen,
			"         Steuerfuss für Einkommenssteuer Einwohnergemeinde Atlantis                                              Prozent          10.00    10.00    10.00\n")),
	})
	refused(t, BaselCity, 2023, places, map[string][]byte{"year not in the header": []byte(list)})
}
