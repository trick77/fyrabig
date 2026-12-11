package tax

import "testing"

func TestGrisons(t *testing.T) {
	// Worked by hand on the indexed tariff; there is no official example.
	number := func(name string) int {
		for _, m := range Municipalities("GR") {
			if m.Name == name {
				return m.Number
			}
		}
		t.Fatalf("no municipality %s", name)
		return 0
	}
	chur := grisonsRates().byNumber[number("Chur")]
	if chur == nil || chur.Municipality != 88_00 || chur.Church[Reformed] != 14_50 || chur.Church[Catholic] != 9_00 {
		t.Fatalf("Chur: %+v", chur)
	}
	// 300 000: a fifteenth is 20 000, the tariff 117.10, a rate of 0.5855 percent: the floor of 1.5 percent holds,
	// simple 4 500.00, the canton 4 140.00.
	if simple := grisonsSimple(300_000, false, 2026); simple != 450_000 {
		t.Errorf("single 300 000: %d", simple)
	}
	if canton, _, _ := grisons(300_000, false, 2026, nil, nil); canton != 414_000 {
		t.Errorf("single 300 000 canton: %d", canton)
	}
	// 375 000: a fifteenth is 25 000, the tariff 452.20, a rate of 1.8088 percent: simple 6 783.00, the canton
	// 6 240.36.
	if simple := grisonsSimple(375_000, false, 2026); simple != 678_300 {
		t.Errorf("single 375 000: %d", simple)
	}
	if canton, _, _ := grisons(375_000, false, 2026, nil, nil); canton != 624_036 {
		t.Errorf("single 375 000 canton: %d", canton)
	}
	// 600 000: a fifteenth is 40 000, a rate of 4.3 percent: the cap of 2 percent holds, simple 12 000.00.
	if simple := grisonsSimple(600_000, false, 2026); simple != 1_200_000 {
		t.Errorf("single 600 000: %d", simple)
	}
	// Married 600 000: 40 000 / 1.9 = 21 052.63, a rate of 0.848 percent: the floor holds, simple 9 000.00.
	if simple := grisonsSimple(600_000, true, 2026); simple != 900_000 {
		t.Errorf("married 600 000: %d", simple)
	}
	// Art. 40a para. 4: 6 199 is free, 6 200 gives 93.00.
	if simple := grisonsSimple(6_199, false, 2026); simple != 0 {
		t.Errorf("6 199: %d", simple)
	}
	if simple := grisonsSimple(6_200, false, 2026); simple != 9_300 {
		t.Errorf("6 200: %d", simple)
	}
	// Chur on the single 375 000: 88 percent of the simple tax give 5 969.04, the Reformed parish's 14.5 percent
	// 983.535 (the integer 983.53), the Catholic 9 percent 610.47.
	canton, municipality, church := grisons(375_000, false, 2026, chur, []string{Reformed})
	if canton != 624_036 || municipality != 596_904 || church != 98_353 {
		t.Errorf("Chur: %d, %d, %d", canton, municipality, church)
	}
	if _, _, church = grisons(375_000, false, 2026, chur, []string{Catholic}); church != 61_047 {
		t.Errorf("Chur, Catholic: %d", church)
	}
}
