package tax

// The canton of Nidwalden. Source throughout: Gesetz über die Steuern des Kantons und der Gemeinden (Steuergesetz, StG)
// of 22 March 2000, NG 521.1, as it stands on 1 January 2026, read 11 December 2026; Regierungsratsbeschluss GS
// 2026-007 for the tariff of Art. 40 in force from 1 January 2026; Landratsbeschluss NG 521.2 and Art. 3a for the
// multiplier.

// nidwaldenTariff is StG Art. 40 and 42: the progressive steps of the income tariff, the whole-income step above Bound,
// the divisor of Art. 40 para. 2 for spouses and single parents (1.85, in hundredths), the quarter of the rate of
// Art. 42 para. 3 and its floor.
type nidwaldenTariff struct {
	Steps   []slice
	Bound   int64
	Flat    int64
	Spouses int64
	Quarter int64
	Floor   int64
}

// nidwaldenTariffs is StG Art. 40 as in force in 2026, the amounts of GS 2026-007: 0 percent on the first 11 600
// francs, 0.5 to 3.3 percent on the steps up to 166 000, 2.75 percent above it. The Steueramt's page calls this the
// "Grundtarif"; Nidwalden has one tariff, and Art. 40 para. 2 divides the rate-setting income by 1.85 for spouses and
// for a parent taxed alone. Art. 42 para. 3 takes a quarter of the rate, at least 0.5 percent.
var nidwaldenTariffs = map[int]nidwaldenTariff{
	2026: {
		Steps: []slice{
			{0, 11_600}, {50, 2_400}, {100, 1_200}, {120, 1_200}, {140, 1_200}, {160, 1_200}, {180, 1_200},
			{200, 1_200}, {220, 1_200}, {240, 1_200}, {260, 1_200}, {280, 8_000}, {290, 17_300}, {300, 31_200},
			{310, 34_700}, {320, 32_800}, {330, 17_200},
		},
		Bound:   166_000,
		Flat:    275,
		Spouses: 185,
		Quarter: 4,
		Floor:   50,
	},
}

// nidwaldenMultipliers is the canton's multiplier in hundredths of a percent of the simple tax: 2.66 units less the
// rebate of 0.05 for 2026, 2.61 (Landratsbeschluss NG 521.2; Art. 3a StG).
var nidwaldenMultipliers = map[int]int64{2026: 261_00}

// nidwaldenRates is the multipliers of Nidwalden's municipalities and parishes: Kantonales Steueramt, "Steuerfüsse
// 2026 (natürliche Personen)". No Christ Catholic church levies a tax.
var nidwaldenRates = multipliersOf("nw_")

// nidwaldenSimple is the simple tax on the capital benefits of one tax year, in Rappen: StG Art. 42 para. 1 taxes them
// apart with a full yearly tax, para. 3 takes a quarter of Art. 40's rate with a floor of 0.5 percent, para. 4 grants
// no deductions. The rate's income is the amount, or for spouses and a parent taxed alone the amount divided by 1.85
// (Art. 40 para. 2), cut down to whole hundreds of francs as the Steueramt's Wegleitung does.
func nidwaldenSimple(amount int64, married bool, year int) int64 {
	t := nidwaldenTariffs[edition(nidwaldenTariffs, year)]
	income := amount * 100
	if married {
		income = whole100(amount * 100 * 100 / t.Spouses)
	}
	floor := amount * 100 * t.Floor / 10_000
	if income <= 0 {
		return floor
	}
	tax := progressive(income, t.Steps)
	if income >= t.Bound*100 {
		tax = income * t.Flat
	}
	return max(mulDiv(amount*100, tax, income)/scale/t.Quarter, floor)
}

// nidwalden is the canton's, the municipality's and the churches' tax on the capital benefits of one tax year, in
// Rappen: the simple tax times each one's multiplier (Art. 3 para. 4).
func nidwalden(amount int64, married bool, year int, m *Multipliers, confessions []string) (canton, municipality, church int64) {
	simple := nidwaldenSimple(amount, married, year)
	canton = times(simple, nidwaldenMultipliers[edition(nidwaldenMultipliers, year)])
	if m == nil {
		return canton, 0, 0
	}
	return canton, times(simple, m.Municipality), churches(simple, m, confessions)
}
