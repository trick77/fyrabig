package tax

import "testing"

func TestSolothurn(t *testing.T) {
	// Official: Steuerbuch § 44 Nr. 1's example for 2026: 48 120 francs, splitting, gives a rate of 2.8472569 percent
	// and an income tax of 1 370.10. The rest is worked by hand.
	number := func(name string) int {
		for _, m := range Municipalities("SO") {
			if m.Name == name {
				return m.Number
			}
		}
		t.Fatalf("no municipality %s", name)
		return 0
	}
	city := solothurnRates().byNumber[number("Solothurn")]
	if city == nil || city.Municipality != 112_00 || city.Church[Catholic] != 21_00 ||
		city.Church[Reformed] != 16_00 || city.Church[ChristCatholic] != 19_00 {
		t.Fatalf("Solothurn: %+v", city)
	}
	if got := solothurnIncome(48_120, true, 2026); got != 137_010 {
		t.Errorf("48 120 married: %d", got)
	}
	// The capital benefit of 48 120 for a married person: a quarter of 1 370.10 is 342.52, the canton's 104 percent
	// 356.22.
	if canton, _, _ := solothurn(48_120, true, 2026, nil, nil); canton != 35_622 {
		t.Errorf("48 120 married canton: %d", canton)
	}
	// Single 200 000: 8 428.50 up to 101 100 and 98 900 at 11.5 percent, 11 373.50: 19 802.00, a rate of 9.901
	// percent. A quarter is 4 950.50, the canton's 104 percent 5 148.52.
	if got := solothurnIncome(200_000, false, 2026); got != 1_980_200 {
		t.Errorf("single 200 000: %d", got)
	}
	if canton, _, _ := solothurn(200_000, false, 2026, nil, nil); canton != 514_852 {
		t.Errorf("single 200 000 canton: %d", canton)
	}
	// Above 319 900 the whole income is taxed at 10.5 percent: 400 000 gives 42 000.00, a quarter 10 500.00.
	if got := solothurnIncome(400_000, false, 2026); got != 4_200_000 {
		t.Errorf("single 400 000: %d", got)
	}
	// Married 400 000: 400 000 / 1.9 = 210 526.32, the tariff 21 012.53, a rate of 9.9809499 percent (to seven
	// decimals); on 400 000 that is 39 923.80, a quarter 9 980.95.
	if got := solothurnIncome(400_000, true, 2026); got != 3_992_380 {
		t.Errorf("married 400 000: %d", got)
	}
	// Solothurn on the single 200 000: its 112 percent give 5 544.56, the Catholic parish's 21 percent 1 039.605
	// (the integer 1 039.60), the Reformed 16 percent 792.08, the Christ Catholic 19 percent 940.59.
	canton, municipality, church := solothurn(200_000, false, 2026, city, []string{Catholic})
	if canton != 514_852 || municipality != 554_456 || church != 103_960 {
		t.Errorf("Solothurn, Catholic: %d, %d, %d", canton, municipality, church)
	}
	for confession, want := range map[string]int64{Reformed: 79_208, ChristCatholic: 94_059} {
		if _, _, church := solothurn(200_000, false, 2026, city, []string{confession}); church != want {
			t.Errorf("Solothurn, %s: %d", confession, church)
		}
	}
}
