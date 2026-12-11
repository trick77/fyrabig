package tax

// The canton of Graubünden. Source throughout: Steuergesetz für den Kanton Graubünden (StG) of 8 June 1986, BR 720.000,
// as it stands since 1 January 2026, read 11 December 2026; Steuerverwaltung Graubünden, Praxisfestlegung 023-01, for
// the floor and cap "jeweils zum aktuellen Steuerfuss".

// grisonsTariff is StG Art. 39 and 40a: the progressive steps of the income tariff, the whole-income step above Bound,
// the divisor of Art. 39 para. 2 for spouses (1.9, in tenths), the fifteenth of Art. 40a para. 1, its floor and cap in
// hundredths of a percent, and the free limit of para. 4.
type grisonsTariff struct {
	Steps     []slice
	Bound     int64
	Flat      int64
	Spouses   int64
	Fifteenth int64
	Floor     int64
	Cap       int64
	Free      int64
}

// grisonsTariffs is the tariff of Art. 39 as indexed for the tax period 2025, the year the amounts hold from; edition
// serves later years with them. The act's base amounts move with the consumer price index (Art. 4); the indexed figures
// are those of the Eidgenössische Steuerverwaltung, Kantonsblatt Graubünden, February 2026 — the canton publishes no
// table of its own. They are the base times 1.09: 16 895, 1 090, 2 180, 6 540, 4 360, 21 800, 109 000, 343 895; above
// 780 440 the whole income is taxed at 11 percent. Art. 40a para. 4: benefits under 6 200 are free.
var grisonsTariffs = map[int]grisonsTariff{
	2025: {
		Steps: []slice{
			{0, 16_895}, {250, 1_090}, {400, 1_090}, {500, 1_090}, {600, 1_090}, {650, 1_090}, {700, 2_180},
			{800, 6_540}, {850, 4_360}, {900, 4_360}, {950, 4_360}, {1030, 21_800}, {1060, 21_800}, {1070, 21_800},
			{1120, 109_000}, {1130, 109_000}, {1140, 109_000}, {1160, 343_895},
		},
		Bound:     780_440,
		Flat:      1100,
		Spouses:   19,
		Fifteenth: 15,
		Floor:     150,
		Cap:       200,
		Free:      6_200,
	},
}

// grisonsMultipliers is the canton's multiplier in hundredths of a percent of the simple tax: 92 percent for 2026
// (Grosser Rat, decisions on the budget 2026).
var grisonsMultipliers = map[int]int64{2026: 92_00}

// grisonsRates is the multipliers of Graubünden's municipalities and parishes: Steuerverwaltung, "Gemeindesteuerfüsse
// 2026". Municipalities and churches levy in percent of the simple cantonal tax (Gesetz über die Gemeinde- und
// Kirchensteuern, BR 720.200, Art. 4 and 24). No Christ Catholic church levies a tax.
var grisonsRates = multipliersOf("gr_")

// grisonsSimple is the simple tax on the capital benefits of one tax year, in Rappen: StG Art. 40a para. 1 taxes them
// at the rate a yearly benefit of a fifteenth would get, with a minimum rate of 1.5 and a maximum of 2 percent, para. 2
// grants no deductions, para. 3 adds up one year's benefits, para. 4 frees those under 6 200. Spouses' rate-setting
// income is divided by 1.9 (Art. 39 para. 2), a parent's too (para. 3). The rate is bounded, not the tariff.
func grisonsSimple(amount int64, married bool, year int) int64 {
	t := grisonsTariffs[edition(grisonsTariffs, year)]
	if amount < t.Free {
		return 0
	}
	income := amount * 100 / t.Fifteenth
	if married {
		income = income * 10 / t.Spouses
	}
	if income <= 0 {
		return 0
	}
	tax := progressive(income, t.Steps)
	if income > t.Bound*100 {
		tax = income * t.Flat
	}
	rate := mulDiv(amount*100, tax, income) / scale
	return min(max(rate, amount*100*t.Floor/10_000), amount*100*t.Cap/10_000)
}

// grisons is the canton's, the municipality's and the churches' tax on the capital benefits of one tax year, in Rappen:
// the simple tax times each one's multiplier.
func grisons(amount int64, married bool, year int, m *Multipliers, confessions []string) (canton, municipality, church int64) {
	simple := grisonsSimple(amount, married, year)
	canton = times(simple, grisonsMultipliers[edition(grisonsMultipliers, year)])
	if m == nil {
		return canton, 0, 0
	}
	return canton, times(simple, m.Municipality), churches(simple, m, confessions)
}
