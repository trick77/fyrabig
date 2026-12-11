package tax

import "testing"

func TestGlarus(t *testing.T) {
	// Worked by hand from StG Art. 36; there is no official example.
	number := func(name string) int {
		for _, m := range Municipalities("GL") {
			if m.Name == name {
				return m.Number
			}
		}
		t.Fatalf("no municipality %s", name)
		return 0
	}
	north := glarusMunicipal().byNumber[number("Glarus Nord")]
	town := glarusMunicipal().byNumber[number("Glarus")]
	south := glarusMunicipal().byNumber[number("Glarus Süd")]
	if north == nil || north.Municipality != 63_00 || north.Church[Reformed] != 8_00 || !north.Varies {
		t.Fatalf("Glarus Nord: %+v", north)
	}
	if town == nil || town.Municipality != 61_00 || town.Church[Reformed] != 7_50 ||
		town.Church[Catholic] != 8_00 || !town.Varies {
		t.Fatalf("Glarus: %+v", town)
	}
	if south == nil || south.Municipality != 63_00 || !south.Varies {
		t.Fatalf("Glarus Süd: %+v", south)
	}
	// 400 000 at 4 percent is a simple tax of 16 000.00. The canton takes 59.7 percent: 9 552.00.
	if canton, _, _ := glarus(400_000, false, 2026, nil, nil); canton != 955_200 {
		t.Errorf("canton: %d", canton)
	}
	// Glarus Nord: 63 percent gives 10 080.00, the Reformed parish's 8 percent 1 280.00.
	canton, municipality, church := glarus(400_000, false, 2026, north, []string{Reformed})
	if canton != 955_200 || municipality != 1_008_000 || church != 128_000 {
		t.Errorf("Glarus Nord: %d, %d, %d", canton, municipality, church)
	}
	// Glarus: 61 percent gives 9 760.00, the Reformed 7.5 percent 1 200.00, the Catholic 8 percent 1 280.00.
	canton, municipality, church = glarus(400_000, false, 2026, town, []string{Reformed})
	if canton != 955_200 || municipality != 976_000 || church != 120_000 {
		t.Errorf("Glarus: %d, %d, %d", canton, municipality, church)
	}
	if _, _, church = glarus(400_000, false, 2026, town, []string{Catholic}); church != 128_000 {
		t.Errorf("Glarus, Catholic: %d", church)
	}
	// One rate whatever the household.
	if canton, municipality, _ = glarus(400_000, true, 2026, north, nil); canton != 955_200 || municipality != 1_008_000 {
		t.Errorf("married: %d, %d", canton, municipality)
	}
}
