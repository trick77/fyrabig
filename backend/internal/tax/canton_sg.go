package tax

// The canton of St. Gallen. Source throughout: Steuergesetz (StG) of 9 April 1998, sGS 811.1, as it stands on
// 1 January 2026, read 10 December 2026.

// stGallenRates is StG Art. 52 para. 2, unchanged since 2016: the simple tax is 2.0 percent for spouses taxed
// together and 2.2 percent for everyone else, in hundredths of a percent. Para. 3 gives single parents the
// spouses' rate; children are not asked for, so they are worked out as everyone else.
var stGallenRates = map[int]struct{ Single, Married int64 }{
	2026: {Single: 220, Married: 200},
}

// stGallenMultipliers is the canton's own multiplier (StG Art. 6 para. 2: set by the Kantonsrat with the budget) in
// hundredths of a percent of the simple tax: 105 percent for 2026. Kantonales Steueramt, Steuerbuch StB 6 Nr. 1.
var stGallenMultipliers = map[int]int64{2026: 105_00}

// stGallenParishes is the multipliers of St. Gallen's municipalities and parishes: Kantonales Steueramt,
// "Steuerfüsse der Gemeinden des Kantons St. Gallen im Jahr 2026".
var stGallenParishes = multipliersOf("sg_")

// stGallen is the canton's, the municipality's and the churches' tax on the capital benefits of one tax year, in
// Rappen: a full yearly tax apart from all other income, without deductions (Art. 52 paras. 1 and 4), the simple
// tax times each one's multiplier (Art. 5 and 6). Benefits of one year and of both spouses are added up
// (Steuerbuch StB 52 Nr. 1; registered partners Art. 12bis). The act rounds nothing here.
func stGallen(amount int64, married bool, year int, m *Multipliers, confessions []string) (canton, municipality, church int64) {
	rates := stGallenRates[edition(stGallenRates, year)]
	rate := rates.Single
	if married {
		rate = rates.Married
	}
	simple := amount * 100 * rate / scale
	canton = times(simple, stGallenMultipliers[edition(stGallenMultipliers, year)])
	if m == nil {
		return canton, 0, 0
	}
	return canton, times(simple, m.Municipality), churches(simple, m, confessions)
}
