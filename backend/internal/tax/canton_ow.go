package tax

// The canton of Obwalden. Source throughout: Steuergesetz (StG) of 30 October 1994, GDB 641.4, as it stands on
// 1 January 2026, read 11 December 2026; Gesetz über das Projekt Hochwassersicherheit Sarneraatal (GDB 740.2) Art. 8
// for the earmarked part of the canton's multiplier.

// obwaldenRates is StG Art. 38 para. 1 (the simple tax on the taxable income is 1.8 percent) with Art. 40 para. 2 (a
// capital benefit is taxed at two fifths of the tariff that would apply to an income of its amount), both in
// hundredths of a percent: Rate 180 and Share 2 of 5, so that the 0.72 percent is not written as a bare figure.
// Art. 38 para. 2 leaves out what lies below whole hundreds of francs; Art. 40 para. 3 gives no social deductions.
var obwaldenRates = map[int]struct{ Rate, Share int64 }{
	2026: {Rate: 180, Share: 2},
}

// obwaldenMultipliers is the canton's multiplier in hundredths of a percent of the simple tax: 3.15 units (StG
// Art. 2) and 0.10 for the flood protection of the Sarneraa valley (GDB 740.2 Art. 8), together 3.25 units for 2026.
var obwaldenMultipliers = map[int]int64{2026: 325_00}

// obwaldenMunicipal is the multipliers of Obwalden's municipalities and parishes: Steuerverwaltung, "Steuerfüsse
// 2001–2026".
var obwaldenMunicipal = multipliersOf("ow_")

// obwalden is the canton's, the municipality's and the churches' tax on the capital benefits of one tax year, in
// Rappen: a full yearly tax apart from all other income, without the social deductions (Art. 40 paras. 1 and 3), at
// two fifths of the income tariff (para. 2) of the amount cut to whole hundreds of francs (Art. 38 para. 2), times each
// one's multiplier (Art. 2). Benefits of one year and of both spouses are added up (Wegleitung: the spouse's benefits
// are added).
func obwalden(amount int64, _ bool, year int, m *Multipliers, confessions []string) (canton, municipality, church int64) {
	rates := obwaldenRates[edition(obwaldenRates, year)]
	simple := whole100(amount*100) * rates.Rate / scale * rates.Share / 5
	canton = times(simple, obwaldenMultipliers[edition(obwaldenMultipliers, year)])
	if m == nil {
		return canton, 0, 0
	}
	return canton, times(simple, m.Municipality), churches(simple, m, confessions)
}
