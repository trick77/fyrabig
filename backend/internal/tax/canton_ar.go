package tax

// The canton of Appenzell Ausserrhoden. Source throughout: Steuergesetz (StG) of 21 May 2000, bGS 621.11, as it stands
// since 1 January 2025 with Anhang 1 (adjustment for inflation as of 1 January 2024, Amtsblatt Nr. 51 of 22 December
// 2023), read 11 December 2026.

// outerTariff is one of StG Art. 41 para. 1's two tariffs: the rate in ten-thousandths of a percent on the first
// Bound francs of the benefit and on what lies above, so that 1.3333 percent fits.
type outerTariff struct {
	Bound, Low, High int64
}

// appenzellOuterTariffs is Art. 41 para. 1 as in force in 2026, with the bound of Anhang 1 at 417 200 francs: 0.75
// percent and 1 percent for the married tariff (lit. a), 1 percent and 1.3333 percent for the single one (lit. b). A
// parent taxed alone has the married tariff (the default in tax.go).
var appenzellOuterTariffs = map[int]struct{ Single, Married outerTariff }{
	2026: {
		Single:  outerTariff{Bound: 417_200, Low: 1_0000, High: 1_3333},
		Married: outerTariff{Bound: 417_200, Low: 7500, High: 1_0000},
	},
}

// appenzellOuterMultipliers is the canton's multiplier in hundredths of a percent of the simple tax: 3.30 units for
// 2026. Kantonale Steuerverwaltung, "Steuerfüsse 2026 natürliche Personen".
var appenzellOuterMultipliers = map[int]int64{2026: 330_00}

// appenzellOuterRates is the multipliers of Appenzell Ausserrhoden's municipalities and parishes: Kantonale
// Steuerverwaltung, "Steuerfüsse 2026 natürliche Personen". No Christ Catholic parish levies a tax.
var appenzellOuterRates = multipliersOf("ar_")

// appenzellOuterSimple is the simple tax on one tax unit's capital benefits of one tax year, in Rappen.
func appenzellOuterSimple(amount int64, married bool, year int) int64 {
	t := appenzellOuterTariffs[edition(appenzellOuterTariffs, year)]
	tariff := t.Single
	if married {
		tariff = t.Married
	}
	rappen := amount * 100
	low := min(rappen, tariff.Bound*100)
	return (low*tariff.Low + (rappen-low)*tariff.High) / 1_000_000
}

// appenzellOuter is the canton's, the municipality's and the churches' tax on the capital benefits of one tax year, in
// Rappen: StG Art. 41 para. 1 taxes them apart with a full yearly tax at the two-step tariff above, para. 2 grants no
// deductions; times each one's multiplier (Art. 2). The act says nothing further about adding up, so a year's benefits
// of the tax unit are taxed together.
func appenzellOuter(amount int64, married bool, year int, m *Multipliers, confessions []string) (canton, municipality, church int64) {
	simple := appenzellOuterSimple(amount, married, year)
	canton = times(simple, appenzellOuterMultipliers[edition(appenzellOuterMultipliers, year)])
	if m == nil {
		return canton, 0, 0
	}
	return canton, times(simple, m.Municipality), churches(simple, m, confessions)
}
