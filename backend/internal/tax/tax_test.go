package tax

import (
	"reflect"
	"testing"
)

// Each step of the federal tariff follows from the one before it: a figure mistyped breaks the chain. The article
// itself rounds the amounts of the basic tariff to 5 Rappen, so the chain is off by up to that.
func TestFederalTariffIsConsistent(t *testing.T) {
	for year, tariff := range federalTariffs {
		for name, steps := range map[string][]step{"single": tariff.Single, "married": tariff.Married} {
			for i := 1; i < len(steps); i++ {
				before, s := steps[i-1], steps[i]
				want := before.Base + (s.From-before.From)/100*before.Per
				if off := s.Base - want; off < -5 || off > 5 {
					t.Errorf("%d %s: from %d the tax is %d Rappen, the step before leads to %d", year, name, s.From, s.Base, want)
				}
			}
		}
	}
}

func TestFederal(t *testing.T) {
	for name, c := range map[string]struct {
		amount  int64
		married bool
		year    int
		want    int64 // Rappen
	}{
		// Worked out by hand on DBG Art. 36 as in force 2026, then a fifth (Art. 38 para. 2).
		// 10 936.55 + 3149 steps of 13.20 = 52 503.35.
		"single": {500_000, false, 2026, 10_500_67},
		// 5 692.00 + 3476 steps of 13.00 = 50 880.00.
		"married": {500_000, true, 2026, 10_176_00},
		// What lies between two steps of 100 francs is not counted.
		"between steps":    {500_099, false, 2026, 10_500_67},
		"below the tariff": {15_000, false, 2026, 0},
		// (33 200 - 15 200) / 100 steps of 0.77 = 138.60.
		"first step": {33_200, false, 2026, 27_72},
		// The top: 11.5 % of everything, a fifth of it 2.3 %.
		"top single":  {1_000_000, false, 2026, 23_000_00},
		"top married": {1_000_000, true, 2026, 23_000_00},
		// 2027 has its own steps: 10 981.70 + 3141 steps of 13.20 = 52 442.90.
		"2027": {500_000, false, 2027, 10_488_58},
		// Today's law stands in for the years to come, the first year on record for those before it.
		"later":   {500_000, false, 2040, 10_488_58},
		"earlier": {500_000, false, 2020, 10_500_67},
	} {
		if got := federal(c.amount, c.married, c.year); got != c.want {
			t.Errorf("%s: %d Rappen, want %d", name, got, c.want)
		}
	}
}

func TestZurichSimple(t *testing.T) {
	for name, c := range map[string]struct {
		amount  int64
		married bool
		want    int64 // Rappen
	}{
		// A twentieth is 25 000: 2 % of 5 000, 3 % of 4 800, 4 % of 8 000, 5 % of 200 = 574, times twenty.
		"single": {500_000, false, 11_480_00},
		// A twentieth is 50 000: 128 + 243 + 392 + 560 + 6 % of 400 = 1 347, times twenty.
		"married": {1_000_000, true, 26_940_00},
		// The tariff's rate on a twentieth of 12 500 is below the 2 % of StG § 37 para. 1.
		"floor":         {250_000, false, 5_000_00},
		"floor married": {500_000, true, 10_000_00},
		// Into the last band: a twentieth of 6 000 000 is 300 000, 33 300 of it at 13 %.
		"top": {6_000_000, false, 20 * (100 + 144 + 320 + 485 + 672 + 917 + 1_408 + 3_060 + 3_370 + 5_863 + 8_316 + 4_329) * 100},
	} {
		if got := zurichSimple(c.amount, c.married, 2026); got != c.want {
			t.Errorf("%s: %d Rappen, want %d", name, got, c.want)
		}
	}
}

// The city of Zurich in 2026: 119 % for the municipality, 10 % for the reformed and the catholic church, 14 % for
// the christ-catholic one.
const zurichCity = 261

func TestCompare(t *testing.T) {
	in := Inputs{
		Municipality: zurichCity,
		Confession:   Reformed, PartnerConfession: None,
		Assets: []Asset{
			{Owner: Me, Kind: Fund, Amount: 400_000, Year: 2030},
			{Owner: Me, Kind: Pillar3a, Amount: 100_000, Year: 2029},
			{Owner: Partner, Kind: Pillar3a, Amount: 100_000, Year: 2030},
			// Not entered yet.
			{Owner: Me, Kind: Vested, Amount: 50_000},
			{Owner: Me, Kind: Vested, Year: 2031},
		},
	}
	res := Compare(in, Household{Canton: "ZH", Couple: true, Joint: true})
	if !res.Cantonal || !res.Municipal || res.Varies {
		t.Fatalf("flags: %+v", res)
	}
	if want := (Editions{Federal: 2027, Canton: 2026, Multipliers: 2026}); res.Editions != want {
		t.Errorf("editions %+v, want %+v", res.Editions, want)
	}
	// 2029, 100 000 for a couple: federal 1 569 + 46 steps of 5.00 = 1 799, a fifth 359.80. Zurich at the floor:
	// 2 000 simple; canton 95 %, city 119 %, church 10 % on one half.
	y2029 := Year{Year: 2029, Amount: 100_000, Levels: Levels{Federal: 360, Canton: 1_900, Municipality: 2_380, Church: 100, Total: 4_740}}
	// 2030, 500 000 together: federal 5 714 + 3469 steps of 13.00 = 50 811, a fifth 10 162.20. Zurich at the floor:
	// 10 000 simple.
	y2030 := Year{Year: 2030, Amount: 500_000, Levels: Levels{Federal: 10_162, Canton: 9_500, Municipality: 11_900, Church: 500, Total: 32_062}}
	want := &Variant{Years: []Year{y2029, y2030}, Amount: 600_000,
		Levels: Levels{Federal: 10_522, Canton: 11_400, Municipality: 14_280, Church: 600, Total: 36_802}}
	if !reflect.DeepEqual(res.Plan, want) {
		t.Errorf("plan:\n got %+v\nwant %+v", res.Plan, want)
	}
	// Everything in the first year, 600 000: federal 5 714 + 4469 steps of 13.00 = 63 811, a fifth 12 762.20.
	// Zurich: a twentieth is 30 000, 128 + 243 + 4 % of 1 400 = 427, times twenty 8 540, below the floor of 12 000.
	together := &Variant{Amount: 600_000,
		Levels: Levels{Federal: 12_762, Canton: 11_400, Municipality: 14_280, Church: 600, Total: 39_042}}
	together.Years = []Year{{Year: 2029, Amount: 600_000, Levels: together.Levels}}
	if !reflect.DeepEqual(res.Together, together) {
		t.Errorf("together:\n got %+v\nwant %+v", res.Together, together)
	}
}

func TestCompareWhoIsTaxedAsOne(t *testing.T) {
	in := Inputs{
		Municipality: zurichCity,
		Confession:   Catholic, PartnerConfession: ChristCatholic,
		Assets: []Asset{
			{Owner: Me, Kind: Fund, Amount: 500_000, Year: 2030},
			{Owner: Partner, Kind: Fund, Amount: 500_000, Year: 2030},
		},
	}
	// Not married: each is taxed alone at the basic tariff, the same year or not. Federal 10 488.58 each (2027's
	// steps). Zurich simple 11 480 each: canton 10 906, city 13 661.20, church 10 % and 14 %.
	res := Compare(in, Household{Canton: "ZH", Couple: true})
	want := Levels{Federal: 2 * 10_489, Canton: 2 * 10_906, Municipality: 2 * 13_661, Church: 1_148 + 1_607}
	want.Total = want.Federal + want.Canton + want.Municipality + want.Church
	if res.Plan == nil || res.Plan.Levels != want || res.Plan.Amount != 1_000_000 {
		t.Errorf("unmarried: %+v, want %+v", res.Plan, want)
	}
	if !reflect.DeepEqual(res.Plan, res.Together) {
		t.Errorf("one year already: together %+v differs from the plan %+v", res.Together, res.Plan)
	}

	// Married: one tax on the million at the couple's tariff. Zurich simple 26 940, each church on one half.
	res = Compare(in, Household{Canton: "ZH", Couple: true, Joint: true})
	want = Levels{Federal: 23_000, Canton: 25_593, Municipality: 32_059, Church: 1_347 + 1_886}
	want.Total = want.Federal + want.Canton + want.Municipality + want.Church
	if res.Plan == nil || res.Plan.Levels != want {
		t.Errorf("married: %+v, want %+v", res.Plan, want)
	}

	// Planned alone: what was once entered for a partner is no part of it.
	res = Compare(in, Household{Canton: "ZH"})
	if res.Plan == nil || res.Plan.Amount != 500_000 || res.Plan.Federal != 10_489 {
		t.Errorf("alone: %+v", res.Plan)
	}
}

func TestCompareWhatIsNotOnRecord(t *testing.T) {
	assets := []Asset{{Owner: Me, Kind: Fund, Amount: 500_000, Year: 2026}}
	for name, c := range map[string]struct {
		in        Inputs
		canton    string
		cantonal  bool
		municipal bool
		varies    bool
		want      Levels
	}{
		// A canton whose tariff is not in yet: the federal tax alone.
		"canton not in": {Inputs{Municipality: 2196, Confession: Reformed, Assets: assets}, "AI", false, false, false,
			Levels{Federal: 10_501, Total: 10_501}},
		"no municipality": {Inputs{Assets: assets}, "ZH", true, false, false,
			Levels{Federal: 10_501, Canton: 10_906, Total: 21_407}},
		// Chosen before the household moved to Zurich: Bern (351) is no municipality of it.
		"municipality of another canton": {Inputs{Municipality: 351, Assets: assets}, "ZH", true, false, false,
			Levels{Federal: 10_501, Canton: 10_906, Total: 21_407}},
		// No confession chosen, or none: no church tax.
		"no church": {Inputs{Municipality: zurichCity, Confession: None, Assets: assets}, "ZH", true, true, false,
			Levels{Federal: 10_501, Canton: 10_906, Municipality: 13_661, Total: 35_068}},
		// Uster (198) levies 112 % in one part and 110 % in another.
		"varies": {Inputs{Municipality: 198, Assets: assets}, "ZH", true, true, true,
			Levels{Federal: 10_501, Canton: 10_906, Municipality: 12_858, Total: 34_265}},
	} {
		res := Compare(c.in, Household{Canton: c.canton})
		if res.Cantonal != c.cantonal || res.Municipal != c.municipal || res.Varies != c.varies {
			t.Errorf("%s: flags %+v", name, res)
		}
		if res.Plan == nil || res.Plan.Levels != c.want {
			t.Errorf("%s: %+v, want %+v", name, res.Plan, c.want)
		}
	}
	// The church tax is in once everyone taxed has a confession, "none" being one; a partner without a pot of his
	// own is taxed only where the couple is taxed as one.
	for name, c := range map[string]struct {
		in   Inputs
		h    Household
		want bool
	}{
		"chosen":           {Inputs{Municipality: zurichCity, Confession: None, Assets: assets}, Household{Canton: "ZH"}, true},
		"not chosen":       {Inputs{Municipality: zurichCity, Assets: assets}, Household{Canton: "ZH"}, false},
		"no municipality":  {Inputs{Confession: Reformed, Assets: assets}, Household{Canton: "ZH"}, false},
		"partner's open":   {Inputs{Municipality: zurichCity, Confession: Reformed, Assets: assets}, Household{Canton: "ZH", Couple: true, Joint: true}, false},
		"partner not paid": {Inputs{Municipality: zurichCity, Confession: Reformed, Assets: assets}, Household{Canton: "ZH", Couple: true}, true},
	} {
		if res := Compare(c.in, c.h); res.Church != c.want {
			t.Errorf("%s: church %v, want %v", name, res.Church, c.want)
		}
	}
	// Nothing entered: no variants, and still what is on record.
	res := Compare(Inputs{}, Household{Canton: "AI"})
	if res.Plan != nil || res.Together != nil || res.Cantonal || res.Editions != (Editions{Federal: 2027}) {
		t.Errorf("empty: %+v", res)
	}
}

func TestDirectory(t *testing.T) {
	zh := Municipalities("ZH")
	if len(zh) != 160 || zh[0] != (Municipality{Number: 1, Name: "Aeugst am Albis", canton: "ZH"}) {
		t.Errorf("Zurich: %d municipalities, first %+v", len(zh), zh[0])
	}
	if Municipalities("XX") != nil {
		t.Error("a canton there is none has municipalities")
	}
	// What the data stands for is read from the names of the embedded files.
	if MunicipalitiesAsOf() != "2026-01-01" || zurichRates().year != 2026 {
		t.Errorf("directory as of %q, multipliers of %d", MunicipalitiesAsOf(), zurichRates().year)
	}
	// Every canton has municipalities, and every municipality of a canton that is in its multipliers.
	total := 0
	for _, c := range []string{"AG", "AI", "AR", "BE", "BL", "BS", "FR", "GE", "GL", "GR", "JU", "LU", "NE", "NW", "OW",
		"SG", "SH", "SO", "SZ", "TG", "TI", "UR", "VD", "VS", "ZG", "ZH"} {
		if len(Municipalities(c)) == 0 {
			t.Errorf("%s: no municipality", c)
		}
		total += len(Municipalities(c))
	}
	if total != len(directory().byNumber) {
		t.Errorf("%d municipalities in the 26 cantons, %d in the directory", total, len(directory().byNumber))
	}
	// In hundredths of a percent of the simple tax: a figure in another unit, or a column shifted, falls out of
	// what a canton's municipalities and parishes levy.
	for code, want := range map[string]struct{ low, high, churchLow, churchHigh int64 }{
		"AG": {40_00, 130_00, 9_00, 30_00},
		"AR": {250_00, 460_00, 0, 85_00},
		"BE": {60_00, 230_00, 5_00, 40_00},
		"BL": {40_00, 80_00, 0, 12_00},
		"BS": {0, 40_00, 0, 0},
		"GE": {20_00, 55_00, 0, 0},
		"FR": {30_00, 105_00, 0, 20_00},
		"GL": {55_00, 70_00, 0, 15_00},
		"GR": {25_00, 135_00, 0, 30_00},
		"JU": {100_00, 260_00, 0, 14_00},
		"LU": {80_00, 250_00, 14_00, 50_00},
		"NE": {55_00, 85_00, 0, 0},
		"NW": {110_00, 260_00, 0, 60_00},
		"OW": {370_00, 540_00, 0, 75_00},
		"SG": {55_00, 160_00, 14_00, 30_00},
		"SH": {55_00, 120_00, 9_00, 16_00},
		"SO": {60_00, 150_00, 0, 30_00},
		"TG": {90_00, 180_00, 0, 35_00},
		"TI": {40_00, 100_00, 0, 0},
		"UR": {85_00, 125_00, 0, 160_00},
		"VD": {40_00, 90_00, 0, 0},
		"ZH": {50_00, 150_00, 1_00, 30_00},
	} {
		c := cantons[code]
		if c.rates().year != 2026 {
			t.Errorf("%s: multipliers of %d", code, c.rates().year)
		}
		for _, m := range Municipalities(code) {
			r := c.rates().byNumber[m.Number]
			if r == nil || r.Municipality < want.low || r.Municipality > want.high {
				t.Errorf("%s %s: multipliers %+v", code, m.Name, r)
				continue
			}
			for _, confession := range []string{Reformed, Catholic, ChristCatholic} {
				if v := r.Church[confession]; v < want.churchLow || v > want.churchHigh {
					t.Errorf("%s %s: %s %d", code, m.Name, confession, v)
				}
			}
		}
		if n := len(c.rates().byNumber); n != len(Municipalities(code)) {
			t.Errorf("%s: %d sets of multipliers for %d municipalities", code, n, len(Municipalities(code)))
		}
	}
	if len(cantons) != 22 {
		t.Errorf("%d cantons are in, the ranges above cover 22", len(cantons))
	}
}

func TestOnlyOneFileOfAKind(t *testing.T) {
	for name, prefix := range map[string]string{"two": "", "none": "xx_"} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("%s: want a panic", name)
				}
			}()
			only(prefix)
		}()
	}
}

// The source line names the tariff of the last year something is drawn in.
func TestEditionsAreTheOnesUsed(t *testing.T) {
	for year, want := range map[int]Editions{
		2026: {Federal: 2026, Canton: 2026},
		2027: {Federal: 2027, Canton: 2026},
		2040: {Federal: 2027, Canton: 2026},
	} {
		res := Compare(Inputs{Assets: []Asset{{Owner: Me, Kind: Fund, Amount: 500_000, Year: year}}}, Household{Canton: "ZH"})
		if res.Editions != want {
			t.Errorf("%d: %+v, want %+v", year, res.Editions, want)
		}
	}
}
