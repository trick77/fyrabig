package tax

import "testing"

func TestNidwalden(t *testing.T) {
	// Worked by hand from StG Art. 40 and 42; there is no official example for capital benefits.
	number := func(name string) int {
		for _, m := range Municipalities("NW") {
			if m.Name == name {
				return m.Number
			}
		}
		t.Fatalf("no municipality %s", name)
		return 0
	}
	buochs := nidwaldenRates().byNumber[number("Buochs")]
	ennetbürgen := nidwaldenRates().byNumber[number("Ennetbürgen")]
	if buochs == nil || buochs.Municipality != 197_00 || buochs.Church[Reformed] != 26_00 ||
		buochs.Church[Catholic] != 38_00 {
		t.Fatalf("Buochs: %+v", buochs)
	}
	if ennetbürgen == nil || !ennetbürgen.Varies {
		t.Fatalf("Ennetbürgen: %+v", ennetbürgen)
	}
	// Single 100 000: the tariff gives 2 447.80 up to 81 300 and 18 700 at 3.1 percent, 579.70; a quarter of the
	// rate gives 611.95. The canton takes 2.61 units: 1 597.1895 by hand, 1 597.18 with the integer arithmetic.
	if simple := nidwaldenSimple(100_000, false, 2026); simple != 61_195 {
		t.Errorf("single 100 000: %d", simple)
	}
	if canton, _, _ := nidwalden(100_000, false, 2026, nil, nil); canton != 159_718 {
		t.Errorf("single 100 000 canton: %d", canton)
	}
	// Single 50 000: 929.20, a quarter 232.30, below the floor of 0.5 percent: 250.00.
	if simple := nidwaldenSimple(50_000, false, 2026); simple != 25_000 {
		t.Errorf("single 50 000: %d", simple)
	}
	// Married 100 000: 100 000 / 1.85 = 54 054.05, cut to 54 000; the tariff gives 1 049.10, a quarter 0.4857
	// percent, below the floor: 500.00.
	if simple := nidwaldenSimple(100_000, true, 2026); simple != 50_000 {
		t.Errorf("married 100 000: %d", simple)
	}
	// Above 166 000 the whole income is taxed at 2.75 percent, a quarter 0.6875: 400 000 gives 2 750.00, married
	// too (216 200 stays above the bound).
	if simple := nidwaldenSimple(400_000, false, 2026); simple != 275_000 {
		t.Errorf("single 400 000: %d", simple)
	}
	if simple := nidwaldenSimple(400_000, true, 2026); simple != 275_000 {
		t.Errorf("married 400 000: %d", simple)
	}
	// Buochs on the single 400 000: 197 percent of the simple tax give 5 417.50, the Catholic parish's 38 percent
	// 1 045.00.
	canton, municipality, church := nidwalden(400_000, false, 2026, buochs, []string{Catholic})
	if canton != 717_750 || municipality != 541_750 || church != 104_500 {
		t.Errorf("Buochs: %d, %d, %d", canton, municipality, church)
	}
}
