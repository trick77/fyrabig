package tax

// The canton of Thurgau. Source throughout: Steuergesetz (StG) of 14 September 1992, RB 640.1, § 39, as it stands
// from 1 January 2025 to 31 December 2026, read 11 December 2026; Thurgauer Steuerpraxis StP 39 Nr. 2 of edition
// 2026-09 for the adding up of one year's benefits and for the single parent.

// thurgauRates is StG § 39 para. 2: the simple tax is 2.4 percent for everyone else and 2.0 percent for spouses in an
// undivided marriage, in hundredths of a percent. Para. 3 gives no social deductions. StP 39 Nr. 2 adds up the
// benefits of one year, those of jointly taxed persons too, and gives a single parent the spouses' rate (StP 37
// Nr. 1).
var thurgauRates = map[int]struct{ Single, Married int64 }{
	2026: {Single: 240, Married: 200},
}

// thurgauMultipliers is the canton's own multiplier (StG § 6: set by the Grosser Rat every year) in hundredths of a
// percent of the simple tax: 109 percent for 2026. Amt für Daten und Statistik des Kantons Thurgau, dataset
// "Staatssteuerfuss Kanton Thurgau" (sk-stat-74, row 2026;109).
var thurgauMultipliers = map[int]int64{2026: 109_00}

// thurgauMunicipal is the multipliers of Thurgau's municipalities and parishes: Amt für Daten und Statistik,
// "Gesamtsteuerfüsse der Thurgauer Gemeinden" (sk-stat-70). Each total includes the canton's 109 percent; the file
// holds what the municipality and each church levy on their own.
var thurgauMunicipal = multipliersOf("tg_")

// thurgau is the canton's, the municipality's and the churches' tax on the capital benefits of one tax year, in
// Rappen: a full yearly tax apart from all other income, without the social deductions (StG § 39 paras. 1 and 3), at
// one rate whatever the amount, times each one's multiplier (StP 39 Nr. 2). Benefits of one year are added up, also
// those of jointly taxed persons.
func thurgau(amount int64, married bool, year int, m *Multipliers, confessions []string) (canton, municipality, church int64) {
	rates := thurgauRates[edition(thurgauRates, year)]
	rate := rates.Single
	if married {
		rate = rates.Married
	}
	simple := amount * 100 * rate / scale
	canton = times(simple, thurgauMultipliers[edition(thurgauMultipliers, year)])
	if m == nil {
		return canton, 0, 0
	}
	return canton, times(simple, m.Municipality), churches(simple, m, confessions)
}
