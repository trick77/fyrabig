package tax

import "testing"

func TestBaselCity(t *testing.T) {
	// Worked by hand from StG § 39; there is no official example.
	number := func(name string) int {
		for _, m := range Municipalities("BS") {
			if m.Name == name {
				return m.Number
			}
		}
		t.Fatalf("no municipality %s", name)
		return 0
	}
	city := baselCityRates().byNumber[number("Basel")]
	bettingen := baselCityRates().byNumber[number("Bettingen")]
	riehen := baselCityRates().byNumber[number("Riehen")]
	if city == nil || city.Municipality != 0 || bettingen == nil || bettingen.Municipality != 37_50 ||
		riehen == nil || riehen.Municipality != 40_00 {
		t.Fatalf("multipliers: %+v, %+v, %+v", city, bettingen, riehen)
	}
	one := func(amount int64) []benefit { return []benefit{{amount: amount}} }
	// 400 000: 25 000 at 3 percent (750), 25 000 at 4 (1 000), 50 000 at 6 (3 000) and 300 000 at 8 (24 000):
	// 28 750.00.
	canton, municipality, church := baselCity(one(400_000), false, 2026, city, nil)
	if canton != 2_875_000 || municipality != 0 || church != 0 {
		t.Errorf("city of Basel: %d, %d, %d", canton, municipality, church)
	}
	// Riehen: the canton's half is 14 375.00, the municipality 40 percent of the full 28 750.00 = 11 500.00.
	canton, municipality, _ = baselCity(one(400_000), false, 2026, riehen, nil)
	if canton != 1_437_500 || municipality != 1_150_000 {
		t.Errorf("Riehen: %d, %d", canton, municipality)
	}
	// Bettingen: the same half, the municipality 37.5 percent = 10 781.25.
	canton, municipality, _ = baselCity(one(400_000), false, 2026, bettingen, nil)
	if canton != 1_437_500 || municipality != 1_078_125 {
		t.Errorf("Bettingen: %d, %d", canton, municipality)
	}
	// Without a municipality the canton's share is what is known: half the tax, 14 375.00.
	if canton, _, _ := baselCity(one(400_000), false, 2026, nil, nil); canton != 1_437_500 {
		t.Errorf("no municipality: %d", canton)
	}
	// Benefits of spouses are not added up: 100 000 each is 4 750.00 each, 9 500.00 together, where 200 000 in
	// one hand is 12 750.00.
	if together, _, _ := baselCity([]benefit{{amount: 100_000}, {amount: 100_000}}, true, 2026, city, nil); together != 950_000 {
		t.Errorf("spouses: %d", together)
	}
	if alone, _, _ := baselCity(one(200_000), false, 2026, city, nil); alone != 1_275_000 {
		t.Errorf("200 000 alone: %d", alone)
	}
	// A Reformed person in Riehen: the church tax is not on record, and the sums say so.
	res := Compare(Inputs{
		Municipality: number("Riehen"), Confession: Reformed,
		Assets: []Asset{{Owner: Me, Kind: Fund, Amount: 400_000, Year: 2026}},
	}, Household{Canton: "BS"})
	if !res.Cantonal || !res.Municipal || res.Church || !res.Unrecorded || res.Plan == nil ||
		res.Plan.Canton != 14_375 || res.Plan.Municipality != 11_500 {
		t.Errorf("Riehen: %+v, %+v", res, res.Plan)
	}
}
