package tax

// The canton of Basel-Stadt. Source throughout: Gesetz über die direkten Steuern (Steuergesetz, StG) of 12 April
// 2000, SG 640.100, as it stands on 1 January 2026, read 11 December 2026.

// baselCityTariffs is StG § 39 para. 1: the tax on a capital benefit in hundredths of a percent, 3 percent on the
// first 25 000 francs, 4 on the next 25 000, 6 on the next 50 000 and 8 on all further amounts. Para. 2 adds up a
// person's several benefits of one tax period and grants no deductions; the tariff is one for everyone and not
// indexed.
var baselCityTariffs = map[int][]slice{
	2026: {{300, 25_000}, {400, 25_000}, {600, 50_000}, {800, 0}},
}

// baselCityShare is the canton's share of the tax in hundredths of a percent for a resident of a municipality that
// levies its own: 50 percent for 2026. StG § 228 para. 1 (Kantonssteuerquote); the municipality's multiplier applies
// to the full tax at the same time.
var baselCityShare = map[int]int64{2026: 50_00}

// baselCityRates is the multipliers of Basel-Stadt's municipalities in percent of the full cantonal tax: Steuerverwaltung
// Basel-Stadt, Merkblatt 18000 "Verzeichnis der Ansätze, Devisenkurse, Abzüge und Freibeträge" of 28 January 2026. The
// city of Basel levies no municipal tax (StG § 2 para. 3) and has no multiplier.
var baselCityRates = multipliersOf("bs_")

// baselCity is the canton's, the municipality's and the churches' tax on the capital benefits of one tax year, in
// Rappen. StG § 39 para. 1 taxes every person's benefits apart, without adding up those of spouses, at one tariff;
// para. 2 grants no deductions. In Bettingen and Riehen the canton levies half of it and the municipality its
// multiplier of the full amount (§ 228 para. 1); the city of Basel levies no municipal tax (§ 2 para. 3). Whether the
// churches tax a capital benefit is in no official text found: church stays 0 and is not on record (canton.unrecorded).
func baselCity(b []benefit, _ bool, year int, m *Multipliers, _ []string) (canton, municipality, church int64) {
	var tax int64
	for _, one := range b {
		tax += progressive(one.amount*100, baselCityTariffs[edition(baselCityTariffs, year)]) / scale
	}
	// The canton levies half of everyone's tax; the other half is the city's full tax or the municipality's. Without
	// a municipality, the canton's share is what is known; in the city it is the whole tax (§ 2 para. 3).
	if m == nil {
		return times(tax, baselCityShare[edition(baselCityShare, year)]), 0, 0
	}
	if m.Municipality == 0 {
		return tax, 0, 0
	}
	return times(tax, baselCityShare[edition(baselCityShare, year)]), times(tax, m.Municipality), 0
}
