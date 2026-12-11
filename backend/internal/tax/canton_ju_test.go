package tax

import "testing"

func TestJura(t *testing.T) {
	// Worked by hand from LI art. 37; there is no official example.
	number := func(name string) int {
		for _, m := range Municipalities("JU") {
			if m.Name == name {
				return m.Number
			}
		}
		t.Fatalf("no municipality %s", name)
		return 0
	}
	boecourt := juraMunicipal().byNumber[number("Boécourt")]
	hauteSorne := juraMunicipal().byNumber[number("Haute-Sorne")]
	if boecourt == nil || boecourt.Municipality != 200_00 || boecourt.Church[Catholic] != 8_00 ||
		boecourt.Church[Reformed] != 8_10 {
		t.Fatalf("Boécourt: %+v", boecourt)
	}
	if hauteSorne == nil || hauteSorne.Church[Catholic] != 7_20 || !hauteSorne.Varies {
		t.Fatalf("Haute-Sorne: %+v", hauteSorne)
	}
	// Married, 200 000: 56 700 at 0.9 percent is 510.30, the next 56 700 at 1.1 percent 623.70, the remaining
	// 86 600 at 1.3 percent 1 125.80: simple 2 259.80. The state's 2.85 units give 6 440.43.
	if simple := progressive(200_000*100, juraTariffs[2026].of(true)) / scale; simple != 225_980 {
		t.Errorf("married simple: %d", simple)
	}
	if canton, _, _ := jura(200_000, true, 2026, nil, nil); canton != 644_043 {
		t.Errorf("married canton: %d", canton)
	}
	// Single, 200 000: 56 700 at 1.1 percent is 623.70, the next 56 700 at 1.3 percent 737.10, the remaining 86 600
	// at 1.7 percent 1 472.20: simple 2 833.00. The state's 2.85 units give 8 074.05.
	if simple := progressive(200_000*100, juraTariffs[2026].of(false)) / scale; simple != 283_300 {
		t.Errorf("single simple: %d", simple)
	}
	// Boécourt's 2.00 units give 5 666.00. The church's rate is a percentage of the state's 8 074.05: the Catholic
	// 8 percent is 645.924, the integer 64 592 Rappen; the Reformed 8.10 percent is 653.998, 65 399 Rappen.
	canton, municipality, church := jura(200_000, false, 2026, boecourt, []string{Catholic})
	if canton != 807_405 || municipality != 566_600 || church != 64_592 {
		t.Errorf("Boécourt, Catholic: %d, %d, %d", canton, municipality, church)
	}
	if _, _, church = jura(200_000, false, 2026, boecourt, []string{Reformed}); church != 65_399 {
		t.Errorf("Boécourt, Reformed: %d", church)
	}
}
