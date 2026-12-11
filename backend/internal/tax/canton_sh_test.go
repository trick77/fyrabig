package tax

import "testing"

func TestSchaffhausen(t *testing.T) {
	// Worked by hand from StG Art. 38 and 40; there is no official example.
	number := func(name string) int {
		for _, m := range Municipalities("SH") {
			if m.Name == name {
				return m.Number
			}
		}
		t.Fatalf("no municipality %s", name)
		return 0
	}
	bargen := schaffhausenRates().byNumber[number("Bargen (SH)")]
	if bargen == nil || bargen.Municipality != 102_00 || bargen.Church[Reformed] != 12_00 ||
		bargen.Church[Catholic] != 13_00 || bargen.Church[ChristCatholic] != 13_50 {
		t.Fatalf("Bargen: %+v", bargen)
	}
	// 100 000: the tariff gives 4 640.00 up to 69 500 and 30 500 at 11 percent, 3 355.00: 7 995.00, a fifth
	// 1 599.00. The canton takes 76 percent: 1 215.24.
	if simple := schaffhausenSimple(100_000, false, 2026); simple != 159_900 {
		t.Errorf("single 100 000: %d", simple)
	}
	if canton, _, _ := schaffhausen(100_000, false, 2026, nil, nil); canton != 121_524 {
		t.Errorf("single 100 000 canton: %d", canton)
	}
	// Above 210 100 of rate-setting income the whole amount is taxed at 9.9 percent: 400 000 gives 39 600.00, a
	// fifth 7 920.00, the canton 6 019.20. 400 000 / 1.9 is above the bound too, so married gives the same.
	if simple := schaffhausenSimple(400_000, false, 2026); simple != 792_000 {
		t.Errorf("single 400 000: %d", simple)
	}
	if simple := schaffhausenSimple(400_000, true, 2026); simple != 792_000 {
		t.Errorf("married 400 000: %d", simple)
	}
	if canton, _, _ := schaffhausen(400_000, false, 2026, nil, nil); canton != 601_920 {
		t.Errorf("single 400 000 canton: %d", canton)
	}
	// Married, 300 000: the rate-setting income is 157 894.74; the tariff gives 12 505.00 up to 141 000 and
	// 16 894.74 at 12 percent, 2 027.37: 14 532.37, a rate of 9.2038 percent; on 300 000 a fifth of 5 522.30 by
	// hand, 5 522.29 with the integer arithmetic.
	if simple := schaffhausenSimple(300_000, true, 2026); simple != 552_229 {
		t.Errorf("married 300 000: %d", simple)
	}
	// Bargen on the single 100 000: its 102 percent give 1 630.98, the Catholic parish's 13 percent 207.87, the
	// Reformed 12 percent 191.88, the Christ Catholic 13.5 percent 215.865, the integer 215.86.
	canton, municipality, church := schaffhausen(100_000, false, 2026, bargen, []string{Catholic})
	if canton != 121_524 || municipality != 163_098 || church != 20_787 {
		t.Errorf("Bargen, Catholic: %d, %d, %d", canton, municipality, church)
	}
	if _, _, church = schaffhausen(100_000, false, 2026, bargen, []string{Reformed}); church != 19_188 {
		t.Errorf("Bargen, Reformed: %d", church)
	}
	if _, _, church = schaffhausen(100_000, false, 2026, bargen, []string{ChristCatholic}); church != 21_586 {
		t.Errorf("Bargen, Christ Catholic: %d", church)
	}
}
