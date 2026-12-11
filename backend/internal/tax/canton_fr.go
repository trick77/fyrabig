package tax

// The canton of Fribourg. Source throughout: Loi sur les impôts cantonaux directs (LICD) of 6 June 2000, RSF 631.1, as
// it stands from 1 January 2025 to 31 December 2026, read 11 December 2026; Service cantonal des contributions,
// "Imposition séparée des prestations en capital — Barème applicable pour les montants touchés dès 2026" of 1 January
// 2026, for the order of operations and the rounding.

// fribourgTariffs is LICD art. 39 al. 2: 1 percent on the first 50 000 francs, then 2, 3 and 4 percent on the next
// 50 000 each and 5 percent on all further amounts.
var fribourgTariffs = map[int][]slice{
	2026: {{100, 50_000}, {200, 50_000}, {300, 50_000}, {400, 50_000}, {500, 0}},
}

// fribourgDeduction is LICD art. 39 al. 2bis: 10 000 francs off the benefit of spouses living together and of a
// parent taxed alone.
const fribourgDeduction = 10_000

// fribourgFree is LICD art. 39 al. 4: a year's capital benefits under 10 000 francs are free.
const fribourgFree = 10_000

// fribourgRates is the coefficients of Fribourg's communes and parishes: Service des communes, "Coefficients et
// taux d'impôts", and the open data of the Catholic and Reformed parish coefficients. No Christ Catholic parish tax
// is on record.
var fribourgRates = multipliersOf("fr_")

// fribourg is the canton's, the municipality's and the churches' tax on the capital benefits of one tax year, in
// Rappen: a full yearly tax apart from all other income, without the social deductions (LICD art. 39 paras. 1 and 3),
// on the amount cut to whole hundreds of francs and less the deduction (para. 2bis). The rates are fixed (art. 2
// al. 2), so no canton multiplier applies. The workbook rounds the cantonal tax, and each communal and parish tax on
// it, to five centimes.
func fribourg(amount int64, married bool, year int, m *Multipliers, confessions []string) (canton, municipality, church int64) {
	tariff := fribourgTariffs[edition(fribourgTariffs, year)]
	base := amount
	if married {
		base = max(amount-fribourgDeduction, 0)
	}
	taxable := whole100(base * 100)
	if taxable < fribourgFree*100 {
		return 0, 0, 0
	}
	canton = round5(progressive(taxable, tariff), scale)
	if m == nil {
		return canton, 0, 0
	}
	return canton, round5(canton*m.Municipality, 10_000), round5(churches(canton, m, confessions), 1)
}
