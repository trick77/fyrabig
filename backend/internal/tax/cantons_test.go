package tax

import (
	"reflect"
	"testing"
)

// francsOf is Rappen as francs, for figures the sources print in francs.
func francsOf(rappen int64) float64 {
	return float64(rappen) / 100
}

func TestBern(t *testing.T) {
	// The city of Bern in 2026: 1.54, the Reformed parish 0.184, the Catholic 0.19.
	city := bernRates().byNumber[351]
	if city == nil || city.Municipality != 154_00 || city.Church[Reformed] != 18_40 || city.Church[Catholic] != 19_00 {
		t.Fatalf("city of Bern: %+v", city)
	}
	// 100 000 alone, by hand on Art. 44 para. 3: 0.65 % of 27 700 = 180.05, 0.85 % of 27 700 = 235.45, 1.10 % of
	// the remaining 44 600 = 490.60: simple tax 906.10. Canton 2.975, city 1.54, parish 0.184.
	canton, municipality, church := bern(100_000, false, 2026, city, []string{Reformed})
	if canton != 2_695_64 || municipality != 1_395_39 || church != 166_72 {
		t.Errorf("100 000 alone: %d, %d, %d", canton, municipality, church)
	}
	// 100 000 married, para. 2: 0.65 % of 55 400 = 360.10, 0.90 % of 44 600 = 401.40: simple tax 761.50. Each
	// church levies on one half: 380.75 at 0.184 and at 0.19.
	canton, _, church = bern(100_000, true, 2026, city, []string{Reformed, Catholic})
	if canton != 2_265_46 || church != 70_05+72_34 {
		t.Errorf("100 000 married: %d, church %d", canton, church)
	}
	// Para. 5: beyond whole hundreds nothing counts. Para. 4: below 5300 francs nothing is owed.
	if a, _, _ := bern(100_099, false, 2026, nil, nil); a != 2_695_64 {
		t.Errorf("100 099: %d", a)
	}
	if a, _, _ := bern(5_299, false, 2026, nil, nil); a != 0 {
		t.Errorf("5 299: %d", a)
	}
	// 5 300 at 0.65 % is 34.45, times 2.975.
	if a, _, _ := bern(5_300, false, 2026, nil, nil); a != 102_48 {
		t.Errorf("5 300: %d", a)
	}
	// 2027: the tariff as before, the canton at 2.93.
	if a, _, _ := bern(100_000, false, 2027, nil, nil); a != 2_654_87 {
		t.Errorf("2027: %d", a)
	}
}

// Bern's limit holds for each spouse: what one of them draws below it stays out of the couple's sum, for the canton
// alone.
func TestBernLeavesOutASpousesSmallBenefit(t *testing.T) {
	couple := Household{Canton: "BE", Couple: true, Joint: true}
	large := Asset{ID: 1, Owner: Me, Kind: Fund, Amount: 100_000, Year: 2026}
	res := Compare(Inputs{Assets: []Asset{large, {ID: 2, Owner: Partner, Kind: Pillar3a, Amount: 5_299, Year: 2026}}}, couple)
	alone, _, _ := bern(100_000, true, 2026, nil, nil)
	sum := federal(105_299, true, 2026)
	if res.Plan == nil || res.Plan.Amount != 105_299 || res.Plan.Canton != francs(alone) || res.Plan.Federal != francs(sum) {
		t.Errorf("small benefit of the partner: %+v, want canton %d on 100 000, federal %d on all", res.Plan, francs(alone), francs(sum))
	}
	// At the limit it counts, and so do two small ones of the same person together.
	both, _, _ := bern(105_300, true, 2026, nil, nil)
	for name, assets := range map[string][]Asset{
		"at the limit": {large, {ID: 2, Owner: Partner, Kind: Pillar3a, Amount: 5_300, Year: 2026}},
		"two of one person": {
			large, {ID: 2, Owner: Partner, Kind: Pillar3a, Amount: 2_650, Year: 2026},
			{ID: 3, Owner: Partner, Kind: Vested, Amount: 2_650, Year: 2026},
		},
	} {
		if res := Compare(Inputs{Assets: assets}, couple); res.Plan == nil || res.Plan.Canton != francs(both) {
			t.Errorf("%s: %+v, want canton %d", name, res.Plan, francs(both))
		}
	}
	// Drawn in one year, the partner's two small ones of different years come together and count.
	res = Compare(Inputs{Assets: []Asset{
		large, {ID: 2, Owner: Partner, Kind: Pillar3a, Amount: 2_650, Year: 2027},
		{ID: 3, Owner: Partner, Kind: Vested, Amount: 2_650, Year: 2028},
	}}, couple)
	if res.Plan == nil || res.Together == nil || res.Plan.Canton != francs(alone) || res.Together.Canton != francs(both) {
		t.Errorf("spread: plan %+v, together %+v", res.Plan, res.Together)
	}
}

// A parent taxed alone has the tariff of married couples, at the Confederation and in every canton but Vaud.
func TestParentTaxedAlone(t *testing.T) {
	assets := []Asset{{ID: 1, Owner: Me, Kind: Fund, Amount: 400_000, Year: 2026}}
	for code, c := range cantons {
		h := Household{Canton: code, People: map[string]Person{Me: {Born: 1961, Sex: Male}}}
		alone := Compare(Inputs{Assets: assets}, h)
		parent := Compare(Inputs{Assets: assets, Parent: true}, h)
		var married int64
		if c.each != nil {
			married, _, _ = c.each([]benefit{{amount: 400_000, age: 65}}, !c.spousesOnly, 2026, nil, nil)
		} else {
			married, _, _ = c.tax(400_000, !c.spousesOnly, 2026, nil, nil)
		}
		if parent.Plan.Federal != francs(federal(400_000, true, 2026)) || parent.Plan.Federal >= alone.Plan.Federal {
			t.Errorf("%s: federal %d as a parent, %d alone", code, parent.Plan.Federal, alone.Plan.Federal)
		}
		// Zurich's floor of 2 percent holds on either tariff at this amount, Schaffhausen's flat 9.9 percent above
		// 210 100 and Nidwalden's flat 2.75 percent above 166 000 leave both at the same rate; Lucerne,
		// Basel-Landschaft, Basel-Stadt, Uri, Glarus and Obwalden have one rate for all.
		lower := parent.Plan.Canton < alone.Plan.Canton
		same := c.spousesOnly || code == "ZH" || code == "LU" || code == "BL" || code == "BS" || code == "UR" ||
			code == "GL" || code == "OW" || code == "SH" || code == "NW"
		if parent.Plan.Canton != francs(married) || lower == same {
			t.Errorf("%s: canton %d as a parent, %d alone", code, parent.Plan.Canton, alone.Plan.Canton)
		}
	}
	// Of an unmarried couple each has a flag of their own; spouses have the tariff anyway.
	both := append(assets, Asset{ID: 2, Owner: Partner, Kind: Fund, Amount: 250_000, Year: 2026})
	unmarried := Household{Canton: "ZH", Couple: true}
	for name, c := range map[string]struct {
		in          Inputs
		me, partner bool
	}{
		"the partner": {Inputs{Assets: both, PartnerParent: true}, false, true},
		"me":          {Inputs{Assets: both, Parent: true}, true, false},
	} {
		want := francs(federal(400_000, c.me, 2026)) + francs(federal(250_000, c.partner, 2026))
		if res := Compare(c.in, unmarried); res.Plan.Federal != want {
			t.Errorf("unmarried couple, %s a parent: federal %d, want %d", name, res.Plan.Federal, want)
		}
	}
	joint := Household{Canton: "ZH", Couple: true, Joint: true}
	if with, without := Compare(Inputs{Assets: both, Parent: true}, joint), Compare(Inputs{Assets: both}, joint); !reflect.DeepEqual(with, without) {
		t.Errorf("spouses: %+v with the flag, %+v without", with.Plan, without.Plan)
	}
}

// The tax office's own figures for canton and city of Bern, tax year 2022 (Steuerverwaltung des Kantons Bern,
// "Belastungsvergleich Kapitalleistung aus Vorsorge", 13 November 2023): that year's slices of Art. 44 (StG as it
// stood on 1 March 2021), canton 3.025, city 1.54. The rates are today's, so the way the article is read is the
// one that gives the office's francs.
func TestBernReadsTheArticleAsTheTaxOfficeDoes(t *testing.T) {
	married := []slice{{65, 52_800}, {90, 52_800}, {115, 105_600}, {130, 105_600}, {150, 211_300}, {180, 316_900}, {190, 528_200}, {200, 0}}
	single := []slice{{65, 26_500}, {85, 26_500}, {110, 52_800}, {115, 52_800}, {130, 105_600}, {160, 158_400}, {185, 264_100}, {190, 528_200}, {200, 0}}
	for _, c := range []struct {
		tariff []slice
		amount int64
		want   int64
	}{
		{single, 27_000, 806}, {single, 48_000, 1_621}, {single, 94_000, 3_873}, {single, 330_000, 18_311},
		{married, 35_000, 1_039}, {married, 55_000, 1_657}, {married, 100_000, 3_506}, {married, 1_750_000, 136_270},
	} {
		simple := progressive(c.amount*100, c.tariff) / scale
		if got := francs(times(simple, 302_50+154_00)); got != c.want {
			t.Errorf("%d: %d francs, the tax office has %d", c.amount, got, c.want)
		}
	}
}

func TestStGallen(t *testing.T) {
	// Steuerbuch StB 52 Nr. 1, no. 6: 580 000 for a married couple, simple tax 11 600.
	// Canton 105 %; a municipality at 119 % whose parishes levy 25 % each.
	m := &Multipliers{Municipality: 119_00, Church: map[string]int64{Reformed: 25_00, Catholic: 25_00}}
	canton, municipality, church := stGallen(580_000, true, 2026, m, []string{Reformed, None})
	if canton != 12_180_00 || municipality != 13_804_00 || church != 1_450_00 {
		t.Errorf("married: %d, %d, %d", canton, municipality, church)
	}
	// Alone 2.2 %: 100 000 gives 2 200.
	if canton, _, _ := stGallen(100_000, false, 2026, nil, nil); canton != 2_310_00 {
		t.Errorf("alone: %d", canton)
	}
	// The city is given by its parishes alone, the first of which is taken; the Christ Catholic parish levies
	// 24 % in the whole canton.
	city := stGallenParishes().byNumber[3203]
	if city == nil || city.Municipality != 138_00 || city.Church[Catholic] != 26_00 || city.Church[Reformed] != 25_00 ||
		city.Church[ChristCatholic] != 24_00 || !city.Varies {
		t.Errorf("city of St. Gallen: %+v", city)
	}
}

func TestAargau(t *testing.T) {
	// Kantonales Steueramt, "Tarif für die Einkommenssteuer 2025" (the tariff of 2026 too), no. 8: a payment of
	// 220 000 francs is 19 105 on tariff A and 15 776 on B, the yearly tax 5 731 and 4 732.
	if got := aargauSimple(220_000, false, 2026); got != 5_731_00 {
		t.Errorf("220 000 alone: %d", got)
	}
	if got := aargauSimple(220_000, true, 2026); got != 4_732_00 {
		t.Errorf("220 000 married: %d", got)
	}
	// The same brochure's table: 100 000 is 6 938 and 4 768, 500 000 is 49 242 and 44 511.
	tariff := aargauTariffs[2026]
	for amount, want := range map[int64][2]int64{100_000: {6_938, 4_768}, 500_000: {49_242, 44_511}} {
		a := progressive(amount*100, tariff) / scale / 100
		b := 2 * progressive(amount*100/2, tariff) / scale / 100
		if a != want[0] || b != want[1] {
			t.Errorf("tariff on %d: A %d, B %d, the table has %d and %d", amount, a, b, want[0], want[1])
		}
	}
	// A small amount is taxed at 1 percent: 30 % of the tariff on 20 000 is far less.
	if got := aargauSimple(20_050, false, 2026); got != 200_00 {
		t.Errorf("at the floor: %d", got)
	}
	// Aarau in 2026: 96 %, the Reformed parish 15 %, and a part of the town in another parish.
	aarau := aargauRates().byNumber[4001]
	if aarau == nil || aarau.Municipality != 96_00 || aarau.Church[Reformed] != 15_00 || !aarau.Varies {
		t.Fatalf("Aarau: %+v", aarau)
	}
	// Canton 100 % and the surcharge of 3 %.
	canton, municipality, church := aargau(220_000, false, 2026, aarau, []string{Reformed})
	if canton != 5_902_93 || municipality != 5_501_76 || church != 859_65 {
		t.Errorf("Aarau: %d, %d, %d", canton, municipality, church)
	}
}

func TestGeneva(t *testing.T) {
	// The canton's tariffs for the tax at source on capital benefits give canton and commune together in percent
	// of the benefit, for a person alone and an average commune ("Barème de l'impôt à la source, prestations en
	// capital", November 2025 for 2026 with 43.44 centimes, November 2026 for 2027 with 43.61).
	for _, c := range []struct {
		year     int
		centimes int64
		amount   int64
		want     float64 // percent
	}{
		{2026, 43_44, 18_600, 0}, {2026, 43_44, 50_050, 2.34}, {2026, 43_44, 100_200, 3.55},
		{2026, 43_44, 251_000, 4.61}, {2026, 43_44, 501_000, 5.25}, {2026, 43_44, 1_001_000, 5.74},
		{2027, 43_61, 100_500, 3.55}, {2027, 43_61, 1_010_000, 5.75},
	} {
		canton, commune, church := geneva(c.amount, false, c.year, &Multipliers{Municipality: c.centimes}, nil)
		got := francsOf(canton+commune) / float64(c.amount) * 100
		if church != 0 || got < c.want-0.005 || got > c.want+0.005 {
			t.Errorf("%d in %d: %.3f %%, the tariff has %.2f", c.amount, c.year, got, c.want)
		}
	}
	// A couple pays the rate of half the sum: twice what one alone pays on the half.
	alone, _, _ := geneva(250_000, false, 2026, nil, nil)
	couple, _, _ := geneva(500_000, true, 2026, nil, nil)
	if off := couple - 2*alone; off < -20 || off > 20 {
		t.Errorf("couple %d, twice one alone %d", couple, 2*alone)
	}
	// By hand, 30 000 alone in 2026: 7.3 % of 3 830, 8.2 % of 2 254, 9.1 % of 2 252, 10 % of 2 254, 10.9 % of
	// 710 = 972.14, a fifth 194.45 after rounding to 5 centimes. Centimes 92.35, less 12 % of 286.80 = 34.40, care
	// at home 1.95; the city of Geneva 45.49 % = 88.45.
	city := genevaRates().byNumber[6621]
	if city == nil || city.Municipality != 45_49 {
		t.Fatalf("city of Geneva: %+v", city)
	}
	canton, commune, _ := geneva(30_000, false, 2026, city, nil)
	if canton != 194_45+92_35-34_40+1_95 || commune != 88_45 {
		t.Errorf("30 000: canton %d, commune %d", canton, commune)
	}
}

func TestVaud(t *testing.T) {
	// Administration cantonale des impôts, "Barème de l'impôt sur le revenu 2026": 300 000 is 36 335.50, and the
	// example at its end, 427 900, is 56 160.00.
	tariff := vaudTariffs[2026]
	for amount, want := range map[int64]int64{300_000: 36_335_50, 427_900: 56_160_00} {
		if got := progressive(amount*100, tariff) / scale; got != want {
			t.Errorf("tariff on %d: %d, the table has %d", amount, got, want)
		}
	}
	// Alone, the benefit sets its own rate: a fifth of 56 160. Canton 155 %, Lausanne 78.5 %.
	lausanne := vaudRates().byNumber[5586]
	if lausanne == nil || lausanne.Municipality != 78_50 {
		t.Fatalf("Lausanne: %+v", lausanne)
	}
	canton, commune, church := vaud(427_950, false, 2026, lausanne, nil)
	if canton != 17_409_60 || commune != 8_817_12 || church != 0 {
		t.Errorf("alone: %d, %d, %d", canton, commune, church)
	}
	// Spouses: the rate of the sum divided by 1.8. 540 000 / 1.8 = 300 000, whose rate is 36 335.50 / 300 000:
	// on 540 000 that is 65 403.90, a fifth 13 080.78.
	if got := vaudBase(540_000, true, 2026); got != 13_080_78 {
		t.Errorf("spouses: %d", got)
	}
	if got := vaudBase(50, false, 2026); got != 0 {
		t.Errorf("below a hundred francs: %d", got)
	}
	// L'Abbaye has fractions that levy on top.
	if m := vaudRates().byNumber[5871]; m == nil || !m.Varies {
		t.Errorf("L'Abbaye: %+v", m)
	}
}

func TestChurchlessCantons(t *testing.T) {
	assets := []Asset{{Owner: Me, Kind: Fund, Amount: 500_000, Year: 2026}}
	for canton, municipality := range map[string]int{"GE": 6621, "NE": 6458, "VD": 5586} {
		// No confession chosen: there is none to choose.
		res := Compare(Inputs{Municipality: municipality, Assets: assets}, Household{Canton: canton})
		if !res.Churchless || !res.Church || !res.Municipal || res.Plan == nil || res.Plan.Church != 0 || res.Plan.Municipality == 0 {
			t.Errorf("%s: %+v, plan %+v", canton, res, res.Plan)
		}
	}
	if res := Compare(Inputs{Municipality: 351, Assets: assets}, Household{Canton: "BE"}); res.Churchless || res.Church {
		t.Errorf("Bern: %+v", res)
	}
}

func TestTariffHelpers(t *testing.T) {
	got := upTo(bound{0, 100}, bound{500, 300}, bound{1000, 0})
	want := []slice{{0, 100}, {500, 200}, {1000, 0}}
	if len(got) != len(want) || got[0] != want[0] || got[1] != want[1] || got[2] != want[2] {
		t.Errorf("upTo: %+v", got)
	}
	// 5 % of 200 francs and 10 % of 100.
	if tax := progressive(400_00, got) / scale; tax != 20_00 {
		t.Errorf("progressive: %d", tax)
	}
	// 12.4 and 12.5, 17.4 and 17.5 Rappen.
	if round5(124, 10) != 10 || round5(125, 10) != 15 || round5(174, 10) != 15 || round5(175, 10) != 20 {
		t.Error("round5")
	}
	// Beyond 64 bits on the way.
	if mulDiv(9_000_000_000_00, 9_000_000_000_00, 9_000_000_000_00) != 9_000_000_000_00 {
		t.Error("mulDiv")
	}
}
