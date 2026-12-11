package tax

import "testing"

func TestObwalden(t *testing.T) {
	// Worked by hand from StG Art. 38 and 40; there is no official example.
	number := func(name string) int {
		for _, m := range Municipalities("OW") {
			if m.Name == name {
				return m.Number
			}
		}
		t.Fatalf("no municipality %s", name)
		return 0
	}
	sarnen := obwaldenMunicipal().byNumber[number("Sarnen")]
	engelberg := obwaldenMunicipal().byNumber[number("Engelberg")]
	if sarnen == nil || sarnen.Municipality != 386_00 || sarnen.Church[Catholic] != 54_00 ||
		sarnen.Church[Reformed] != 54_00 {
		t.Fatalf("Sarnen: %+v", sarnen)
	}
	if engelberg == nil || engelberg.Municipality != 465_00 || engelberg.Church[Catholic] != 0 {
		t.Fatalf("Engelberg: %+v", engelberg)
	}
	// 400 000 at 1.8 percent is 7 200.00, two fifths of it 2 880.00. The canton takes 3.25 units: 9 360.00.
	if canton, _, _ := obwalden(400_000, false, 2026, nil, nil); canton != 936_000 {
		t.Errorf("canton: %d", canton)
	}
	// Sarnen: 3.86 units give 11 116.80, the Catholic parish's 0.54 units 1 555.20.
	canton, municipality, church := obwalden(400_000, false, 2026, sarnen, []string{Catholic})
	if canton != 936_000 || municipality != 1_111_680 || church != 155_520 {
		t.Errorf("Sarnen: %d, %d, %d", canton, municipality, church)
	}
	// Engelberg: 4.65 units give 13 392.00; it levies no church tax.
	canton, municipality, church = obwalden(400_000, false, 2026, engelberg, []string{Catholic})
	if canton != 936_000 || municipality != 1_339_200 || church != 0 {
		t.Errorf("Engelberg: %d, %d, %d", canton, municipality, church)
	}
	// Art. 38 para. 2: what lies below whole hundreds of francs does not count.
	if canton, _, _ := obwalden(400_099, false, 2026, nil, nil); canton != 936_000 {
		t.Errorf("400 099: %d", canton)
	}
	// One rate whatever the household.
	if canton, municipality, _ = obwalden(400_000, true, 2026, sarnen, nil); canton != 936_000 || municipality != 1_111_680 {
		t.Errorf("married: %d, %d", canton, municipality)
	}
}
