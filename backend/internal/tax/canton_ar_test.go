package tax

import "testing"

func TestAppenzellOuter(t *testing.T) {
	// Worked by hand from StG Art. 41 with the bound of Anhang 1; there is no official example.
	number := func(name string) int {
		for _, m := range Municipalities("AR") {
			if m.Name == name {
				return m.Number
			}
		}
		t.Fatalf("no municipality %s", name)
		return 0
	}
	herisau := appenzellOuterRates().byNumber[number("Herisau")]
	lutzenberg := appenzellOuterRates().byNumber[number("Lutzenberg")]
	if herisau == nil || herisau.Municipality != 410_00 || herisau.Church[Reformed] != 60_00 ||
		herisau.Church[Catholic] != 47_00 {
		t.Fatalf("Herisau: %+v", herisau)
	}
	if lutzenberg == nil || lutzenberg.Church[Catholic] != 74_00 || !lutzenberg.Varies {
		t.Fatalf("Lutzenberg: %+v", lutzenberg)
	}
	// Married, 500 000: 417 200 at 0.75 percent is 3 129.00, the remaining 82 800 at 1 percent 828.00: simple
	// 3 957.00. The canton takes 3.30 units: 13 058.10. Herisau's 4.10 units give 16 223.70, the Reformed parish's
	// 0.60 2 374.20.
	if simple := appenzellOuterSimple(500_000, true, 2026); simple != 395_700 {
		t.Errorf("married simple: %d", simple)
	}
	canton, municipality, church := appenzellOuter(500_000, true, 2026, herisau, []string{Reformed})
	if canton != 1_305_810 || municipality != 1_622_370 || church != 237_420 {
		t.Errorf("Herisau, married: %d, %d, %d", canton, municipality, church)
	}
	// Single, 500 000: 417 200 at 1 percent is 4 172.00, the remaining 82 800 at 1.3333 percent 1 103.9724: simple
	// 5 275.9724, cut to 5 275.97. The canton's 3.30 units give 17 410.7089, cut to 17 410.70.
	if simple := appenzellOuterSimple(500_000, false, 2026); simple != 527_597 {
		t.Errorf("single simple: %d", simple)
	}
	if canton, _, _ := appenzellOuter(500_000, false, 2026, nil, nil); canton != 1_741_070 {
		t.Errorf("single canton: %d", canton)
	}
	// 400 000 stays below the bound: 4 000.00.
	if simple := appenzellOuterSimple(400_000, false, 2026); simple != 400_000 {
		t.Errorf("single 400 000: %d", simple)
	}
}
