package tax

import "testing"

func TestLucerne(t *testing.T) {
	// The city of Lucerne in 2026: 1.45 units, the Catholic parish 0.23, the Reformed 0.25, the Christ Catholic 0.31.
	city := lucerneRates().byNumber[1061]
	if city == nil || city.Municipality != 145_00 || city.Church[Catholic] != 23_00 || city.Church[Reformed] != 25_00 || city.Church[ChristCatholic] != 31_00 {
		t.Fatalf("city of Lucerne: %+v", city)
	}
	// Luzerner Steuerbuch, Weisung StG § 58 Nr. 1: 50 000 francs owe 340 francs per unit, 10 000 francs 50. Times
	// 1.45 units for the canton and as many for the city; the Catholic parish 0.23.
	canton, municipality, church := lucerne(50_000, false, 2026, city, []string{Catholic})
	if canton != 493_00 || municipality != 493_00 || church != 78_20 {
		t.Errorf("50 000: %d, %d, %d", canton, municipality, church)
	}
	if a, _, _ := lucerne(10_000, true, 2026, nil, nil); a != 72_50 {
		t.Errorf("10 000: %d", a)
	}
	// From 2028, 1 percent above 40 000: 200 + 100 per unit; the units of 2026 hold on.
	if a, _, _ := lucerne(50_000, false, 2028, nil, nil); a != 435_00 {
		t.Errorf("2028: %d", a)
	}
}

func TestBaselLand(t *testing.T) {
	// Liestal in 2026: 65 percent of the state tax, the Catholic parish 6.75.
	liestal := baselLandRates().byNumber[2829]
	if liestal == nil || liestal.Municipality != 65_00 || liestal.Church[Catholic] != 6_75 || liestal.Church[Reformed] != 0 {
		t.Fatalf("Liestal: %+v", liestal)
	}
	one := func(amount int64) []benefit { return []benefit{{amount: amount}} }
	// § 36: 2 percent of 100 000; the town 65 percent of it, the parish 6.75.
	canton, municipality, church := baselLand(one(100_000), false, 2026, liestal, []string{Catholic})
	if canton != 2_000_00 || municipality != 1_300_00 || church != 135_00 {
		t.Errorf("100 000: %d, %d, %d", canton, municipality, church)
	}
	// 2 percent of 400 000 and 6 percent of the rest, no more than 4.5 percent of all: 1 000 000 owes 44 000, below
	// 45 000; 2 000 000 would owe 104 000, the cap is 90 000.
	for amount, want := range map[int64]int64{1_000_000: 44_000_00, 2_000_000: 90_000_00} {
		if a, _, _ := baselLand(one(amount), false, 2026, nil, nil); a != want {
			t.Errorf("%d: %d, want %d", amount, a, want)
		}
	}
	// Spouses: what each draws is taxed apart, 6 000 each, where together 600 000 would owe 20 000.
	couple := Household{Canton: "BL", Couple: true, Joint: true}
	res := Compare(Inputs{Assets: []Asset{
		{ID: 1, Owner: Me, Kind: Fund, Amount: 300_000, Year: 2026}, {ID: 2, Owner: Partner, Kind: Fund, Amount: 300_000, Year: 2026},
	}}, couple)
	if res.Plan == nil || res.Plan.Canton != 12_000 {
		t.Errorf("spouses: %+v", res.Plan)
	}
}

// Ticino's tax depends on the age and sex of whoever draws; where they are not known the canton is left out.
func TestTicino(t *testing.T) {
	// Circolare 3/2009, example 2: a husband of 51 draws 700 000, his wife of 44 300 000 in the same year. 24 962 and
	// 9 255 a year, 34 217 together; the married tariff of 2026 gives 522.47 on it, 1.53 percent: the floor of 2
	// percent holds, 20 000 on the million, as in the circular.
	both := []benefit{{amount: 700_000, age: 51}, {amount: 300_000, age: 44, female: true}}
	if a, _, _ := ticino(both, true, 2026, nil, nil); a != 20_000_00 {
		t.Errorf("example 2: %d", a)
	}
	// Example 1's man of 60 drawing 450 000, by hand on the single tariff of 2026: 19 701 a year, 276.40 + 5.949
	// percent of 2 301 = 413.28, 2.0978 percent; 9 440.10 on 450 000. Lugano levies 80 percent of it.
	lugano := ticinoRates().byNumber[5192]
	canton, municipality, church := ticino([]benefit{{amount: 450_000, age: 60}}, false, 2026, lugano, []string{Catholic})
	if canton != 9_440_10 || municipality != 7_552_08 || church != 0 {
		t.Errorf("example 1: %d, %d, %d", canton, municipality, church)
	}
	// A woman of 60: 40.84 per mille, 18 378 a year, a lower rate.
	if a, _, _ := ticino([]benefit{{amount: 450_000, age: 60, female: true}}, false, 2026, nil, nil); a >= canton {
		t.Errorf("a woman of 60: %d, a man %d", a, canton)
	}
	// The cap of 3 percent: 3 000 000 at 65 stand for 152 310 a year, taxed at 10.2 percent.
	if a, _, _ := ticino([]benefit{{amount: 3_000_000, age: 65}}, false, 2026, nil, nil); a != 90_000_00 {
		t.Errorf("3 000 000: %d", a)
	}
	// Beyond the table's ages, its ends.
	if ticinoAge(-3) != 0 || ticinoAge(130) != 104 {
		t.Errorf("ages: %d, %d", ticinoAge(-3), ticinoAge(130))
	}

	assets := []Asset{{ID: 1, Owner: Me, Kind: Fund, Amount: 450_000, Year: 2026}}
	in := Inputs{Municipality: 5192, Confession: None, Assets: assets}
	man := map[string]Person{Me: {Born: 1966, Sex: Male}}
	res := Compare(in, Household{Canton: "TI", People: man})
	if !res.Cantonal || !res.Municipal || !res.Church || res.NeedsBirth || res.Plan.Canton != 9_440 || res.Plan.Municipality != 7_552 {
		t.Errorf("born 1966: %+v, %+v", res, res.Plan)
	}
	for name, people := range map[string]map[string]Person{
		"nothing":          nil,
		"no sex":           {Me: {Born: 1966}},
		"no year of birth": {Me: {Sex: Female}},
	} {
		res = Compare(in, Household{Canton: "TI", People: people})
		if res.Cantonal || res.Municipal || res.Church || !res.NeedsBirth || res.Editions.Canton != 0 || res.Plan.Canton != 0 {
			t.Errorf("%s known: %+v, %+v", name, res, res.Plan)
		}
	}
	// The partner's year of birth counts only where the partner is planned.
	if res := Compare(in, Household{Canton: "TI", People: man, Couple: true}); !res.Cantonal {
		t.Errorf("a partner who draws nothing: %+v", res)
	}
}

// A church whose tax on capital benefits is not on record leaves the church column open, and says why.
func TestUnrecordedChurches(t *testing.T) {
	assets := []Asset{{ID: 1, Owner: Me, Kind: Fund, Amount: 100_000, Year: 2026}}
	for name, c := range map[string]struct {
		canton     string
		number     int
		confession string
		church     bool
		unrecorded bool
	}{
		"Basel-Landschaft, Catholic":  {"BL", 2829, Catholic, true, false},
		"Basel-Landschaft, Reformed":  {"BL", 2829, Reformed, false, true},
		"Basel-Landschaft, none":      {"BL", 2829, None, true, false},
		"Ticino, Catholic":            {"TI", 5192, Catholic, false, true},
		"Lucerne, Christ Catholic":    {"LU", 1061, ChristCatholic, true, false},
		"Basel-Landschaft, no church": {"BL", 2829, "", false, false},
	} {
		res := Compare(Inputs{Municipality: c.number, Confession: c.confession, Assets: assets},
			Household{Canton: c.canton, People: map[string]Person{Me: {Born: 1961, Sex: Male}}})
		if res.Church != c.church || res.Unrecorded != c.unrecorded {
			t.Errorf("%s: church %v, unrecorded %v", name, res.Church, res.Unrecorded)
		}
		if !c.church && res.Plan.Church != 0 {
			t.Errorf("%s: church tax %d", name, res.Plan.Church)
		}
	}
	// Spouses, one confession not chosen yet: that is what is said, not the church that is not on record.
	res := Compare(Inputs{Municipality: 2829, Confession: Reformed, Assets: assets}, Household{Canton: "BL", Couple: true, Joint: true})
	if res.Church || res.Unrecorded {
		t.Errorf("a confession missing: church %v, unrecorded %v", res.Church, res.Unrecorded)
	}
}
