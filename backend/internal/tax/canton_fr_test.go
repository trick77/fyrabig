package tax

import "testing"

func TestFribourg(t *testing.T) {
	// Official: the contributions service's workbook stores 50 000 francs → 500.00 for a single person and 400.00 for
	// a married one. The rest is worked by hand.
	number := func(name string) int {
		for _, m := range Municipalities("FR") {
			if m.Name == name {
				return m.Number
			}
		}
		t.Fatalf("no municipality %s", name)
		return 0
	}
	city := fribourgRates().byNumber[number("Fribourg")]
	if city == nil || city.Municipality != 80_00 || city.Church[Catholic] != 6_00 ||
		city.Church[Reformed] != 9_00 {
		t.Fatalf("Fribourg: %+v", city)
	}
	if canton, _, _ := fribourg(50_000, false, 2026, nil, nil); canton != 50_000 {
		t.Errorf("single 50 000: %d", canton)
	}
	if canton, _, _ := fribourg(50_000, true, 2026, nil, nil); canton != 40_000 {
		t.Errorf("married 50 000: %d", canton)
	}
	// 250 000: 500 + 1 000 + 1 500 + 2 000 + 2 500 = 7 500.00; married on 240 000: 7 000.00.
	if canton, _, _ := fribourg(250_000, false, 2026, nil, nil); canton != 750_000 {
		t.Errorf("single 250 000: %d", canton)
	}
	if canton, _, _ := fribourg(250_000, true, 2026, nil, nil); canton != 700_000 {
		t.Errorf("married 250 000: %d", canton)
	}
	// Married 15 000 leaves 5 000, below the limit: nothing. Below 10 000 nothing; from 10 000 on, 1 percent, after
	// cutting to whole hundreds.
	for name, c := range map[string]struct {
		amount  int64
		married bool
		want    int64
	}{
		"married 15 000": {15_000, true, 0},
		"single 9 999":   {9_999, false, 0},
		"single 10 000":  {10_000, false, 10_000},
		"single 10 099":  {10_099, false, 10_000},
	} {
		if canton, _, _ := fribourg(c.amount, c.married, 2026, nil, nil); canton != c.want {
			t.Errorf("%s: %d, want %d", name, canton, c.want)
		}
	}
	// Fribourg on the single 250 000: 80 percent of 7 500.00 give 6 000.00, the Catholic parish's 6 percent 450.00,
	// the Reformed 9 percent 675.00.
	canton, municipality, church := fribourg(250_000, false, 2026, city, []string{Catholic})
	if canton != 750_000 || municipality != 600_000 || church != 45_000 {
		t.Errorf("Fribourg, Catholic: %d, %d, %d", canton, municipality, church)
	}
	if _, _, church = fribourg(250_000, false, 2026, city, []string{Reformed}); church != 67_500 {
		t.Errorf("Fribourg, Reformed: %d", church)
	}
}
