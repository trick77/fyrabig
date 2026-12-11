package tax

import "testing"

func TestNeuchatel(t *testing.T) {
	// Worked by hand on LCdir art. 40bquater and 42; there is no official example.
	number := func(name string) int {
		for _, m := range Municipalities("NE") {
			if m.Name == name {
				return m.Number
			}
		}
		t.Fatalf("no municipality %s", name)
		return 0
	}
	city := neuchatelRates().byNumber[number("Neuchâtel")]
	if city == nil || city.Municipality != 65_00 {
		t.Fatalf("Neuchâtel: %+v", city)
	}
	// Single 200 000: 25 613 at 195 700 and 4 300 at 16.038 percent, 689.63; the base tax is 26 302.63, 13.1513
	// percent, a quarter 3.2878: simple 6 575.66 by hand, 6 575.65 with the integer arithmetic. The canton's 124
	// percent give 8 153.80.
	if simple := neuchatelSimple(200_000, false, 2026); simple != 657_565 {
		t.Errorf("single 200 000: %d", simple)
	}
	if canton, _, _ := neuchatel(200_000, false, 2026, nil, nil); canton != 815_380 {
		t.Errorf("single 200 000 canton: %d", canton)
	}
	// Married 200 000: 52 percent is 104 000, the base tax 11 453.52, 11.013 percent, a quarter 2.7533: simple
	// 5 506.50, the canton 6 828.06.
	if simple := neuchatelSimple(200_000, true, 2026); simple != 550_650 {
		t.Errorf("married 200 000: %d", simple)
	}
	if canton, _, _ := neuchatel(200_000, true, 2026, nil, nil); canton != 682_806 {
		t.Errorf("married 200 000 canton: %d", canton)
	}
	// Single 60 000: 4 312 at 51 500 and 8 500 at 12.672 percent, 1 077.12; 8.98 percent, a quarter 2.245, below
	// the floor: simple 1 500.00, the canton 1 860.00.
	if simple := neuchatelSimple(60_000, false, 2026); simple != 150_000 {
		t.Errorf("single 60 000: %d", simple)
	}
	if canton, _, _ := neuchatel(60_000, false, 2026, nil, nil); canton != 186_000 {
		t.Errorf("single 60 000 canton: %d", canton)
	}
	// Art. 40bquater para. 4: what lies below whole hundreds of francs does not count.
	if simple := neuchatelSimple(200_099, false, 2026); simple != 657_565 {
		t.Errorf("200 099: %d", simple)
	}
	// Neuchâtel's 65 percent on the single 200 000 give 4 274.18 by hand, 4 274.17 with the integer arithmetic.
	canton, municipality, church := neuchatel(200_000, false, 2026, city, nil)
	if canton != 815_380 || municipality != 427_417 || church != 0 {
		t.Errorf("Neuchâtel: %d, %d, %d", canton, municipality, church)
	}
	// A parent taxed alone gets no spouses' 52 percent: the single rate applies (art. 42 lit. c LCdir, the
	// Instructions générales naming married people alone).
	assets := []Asset{{ID: 1, Owner: Me, Kind: Fund, Amount: 200_000, Year: 2026}}
	alone := Compare(Inputs{Assets: assets}, Household{Canton: "NE"})
	parent := Compare(Inputs{Assets: assets, Parent: true}, Household{Canton: "NE"})
	married := Compare(Inputs{Assets: assets}, Household{Canton: "NE", Couple: true, Joint: true})
	if alone.Plan == nil || parent.Plan == nil || married.Plan == nil ||
		parent.Plan.Canton != alone.Plan.Canton || parent.Plan.Canton != 8_154 || parent.Plan.Canton <= married.Plan.Canton {
		t.Errorf("parent: %+v, alone: %+v, married: %+v", parent.Plan, alone.Plan, married.Plan)
	}
}
