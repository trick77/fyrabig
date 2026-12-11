package tax

// The canton of Lucerne. Source throughout: Steuergesetz (StG) of 22 November 1999, SRL 620, as it stands on
// 1 January 2026 (version in force 1 January to 30 September 2026; the one from 1 October 2026 reads the same in
// §§ 58 and 259f), read 11 December 2026.

// lucerneTariffs is the tax per unit on capital benefits, in hundredths of a percent. StG § 58 para. 2: 0.5 percent
// on the first 40 000 francs and 1 percent on what lies above; § 259f, inserted 18 March 2024 (G 2024-074) and in
// force from 1 January 2025: 1.4 percent above 40 000 francs in the three tax years that follow, 2025 to 2027. The
// tariff is the same whatever the civil status and is not adjusted for inflation (§ 61 covers § 57 alone). Luzerner
// Steuerbuch, Band 1, Weisung StG § 58 Nr. 1 of 1 January 2025: "0,5 Prozent auf den ersten CHF 40'000 und von
// 1,4 Prozent bzw. ab dem Jahr 2028 von 1 Prozent ab CHF 40'000".
var lucerneTariffs = map[int][]slice{
	2026: {{50, 40_000}, {140, 0}},
	2028: {{50, 40_000}, {100, 0}},
}

// lucerneUnits is the canton's own multiplier in hundredths of a percent of the tax per unit: 1.45 units for 2026,
// Kantonsratsbeschluss über die Festsetzung des Steuerfusses für die Staatssteuern im Jahr 2026 of 1 December 2025
// (StG § 2 para. 2). The draft for 2027 (1.40 units, AFP 2027-2030, B 112) is not in before its adoption is read.
var lucerneUnits = map[int]int64{2026: 145_00}

// lucerneRates is the units of Lucerne's municipalities and parishes: Dienststelle Steuern, "Steuereinheiten 2026",
// natural persons.
var lucerneRates = multipliersOf("lu_")

// lucerne is the canton's, the municipality's and the churches' tax on the capital benefits of one tax year, in
// Rappen. StG § 58 para. 1: the benefits of a year are added up, those of spouses living together too (Steuerbuch
// § 58 Nr. 1), and taxed apart from all other income with a full yearly tax; para. 3: no social deductions. Each
// is the tax per unit times its units (§ 2, § 236 para. 2); the church tax is levied on members alone and split by
// confession among the members of a family (§ 240). Neither the article nor the Steuerbuch rounds the benefit or the
// tax: the Steuerbuch's example taxes 50 000 francs at 340.
func lucerne(amount int64, _ bool, year int, m *Multipliers, confessions []string) (canton, municipality, church int64) {
	simple := progressive(amount*100, lucerneTariffs[edition(lucerneTariffs, year)]) / scale
	canton = times(simple, lucerneUnits[edition(lucerneUnits, year)])
	if m == nil {
		return canton, 0, 0
	}
	return canton, times(simple, m.Municipality), churches(simple, m, confessions)
}
