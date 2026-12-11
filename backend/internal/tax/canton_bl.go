package tax

// The canton of Basel-Landschaft. Source throughout: Gesetz über die Staats- und Gemeindesteuern (Steuergesetz) of
// 7 February 1974, SGS 331, as it stands on 1 January 2023 (bl.clex.ch, the version in force on 1 January 2026, no
// later one listed), read 11 December 2026.

// baselLandTariff is StG § 36 para. 2: the rate on a capital benefit, in hundredths of a percent, 2 percent on the
// first 400 000 francs and 6 percent on what lies above, "insgesamt aber nicht mehr als 4,5%" of the benefit.
type baselLandTariff struct {
	Low, High, Cap int64
	Bound          int64
}

// baselLandTariffs holds § 36 for each tax year since it reads so; the ESTV's Steuermäppchen for 2026 ("Kapital-
// leistungen aus Vorsorge") states the same.
var baselLandTariffs = map[int]baselLandTariff{2026: {Low: 200, High: 600, Cap: 450, Bound: 400_000}}

// baselLandMultipliers is the canton's own multiplier in hundredths of a percent of the normal state tax (§ 18bis:
// the tax worked out by §§ 34 ff.; § 19bis: set by the Landrat between 95 and 105 percent). 100 percent for 2026:
// Dekret über den Steuerfuss, SGS 331.2, § 18, as it stands on 1 January 2026.
var baselLandMultipliers = map[int]int64{2026: 100_00}

// baselLandRates is the multipliers of Basel-Landschaft's municipalities and of the Roman Catholic parishes, in
// percent of the state tax: Statistisches Amt, "Steuerfüsse und Steuersätze der Einwohner- und Kirchgemeinden"
// (T_26_18). The Reformed and the Christ Catholic parishes levy in percent of the taxable income, and no saved
// source says how that applies to a capital benefit taxed apart: theirs is not on record (canton.unrecorded).
var baselLandRates = multipliersOf("bl_")

// baselLandSimple is the normal state tax on one person's capital benefits of one tax year, in Rappen.
func baselLandSimple(amount int64, year int) int64 {
	t := baselLandTariffs[edition(baselLandTariffs, year)]
	rappen := amount * 100
	low := min(rappen, t.Bound*100)
	tax := (low*t.Low + (rappen-low)*t.High) / 10_000
	return min(tax, rappen*t.Cap/10_000)
}

// baselLand is the canton's, the municipality's and the churches' tax on the capital benefits of one tax year, in
// Rappen. § 36 para. 3: one person's benefits of a calendar year are added up, those of spouses taxed together are
// not ("werden untereinander nicht zusammengerechnet"); no social deductions. The rate is one for everyone. The
// municipality levies in percent of the normal state tax (§ 19 para. 2), the parishes as their meeting sets it
// (Kirchengesetz, SGS 191, as it stands on 1 January 2020, § 8a), of a family of mixed confession in proportion. Nothing is rounded.
func baselLand(b []benefit, _ bool, year int, m *Multipliers, confessions []string) (canton, municipality, church int64) {
	var simple int64
	for _, one := range b {
		simple += baselLandSimple(one.amount, year)
	}
	canton = times(simple, baselLandMultipliers[edition(baselLandMultipliers, year)])
	if m == nil {
		return canton, 0, 0
	}
	return canton, times(simple, m.Municipality), churches(simple, m, confessions)
}
