package tax

// The canton of Schaffhausen. Source throughout: Gesetz über die direkten Steuern (StG) of 20 March 2000, SHR 641.100,
// as it stands from 1 January to 31 December 2026, read 11 December 2026; Verordnung über die direkten Steuern (SHR
// 641.111) § 30 for the adding up of one tax period's benefits.

// schaffhausenTariff is StG Art. 38: the progressive steps of para. 1 lit. a to m, the bound above which lit. n taxes
// the whole income at Flat, the divisor of para. 2 for spouses and single parents (1.9, in tenths), and the fifth of
// Art. 40 para. 2.
type schaffhausenTariff struct {
	Steps   []slice
	Bound   int64
	Flat    int64
	Spouses int64
	Share   int64
}

// schaffhausenTariffs is StG Art. 38 as in force in 2026: 0 percent on the first 6 300 francs and 1 to 12 percent on
// the steps up to 210 100, 9.9 percent above it; the rate-setting income of spouses and single parents is divided by
// 1.9 (para. 2). Each step is the rate on what lies above the line before.
var schaffhausenTariffs = map[int]schaffhausenTariff{
	2026: {
		Steps: []slice{
			{0, 6_300}, {100, 300}, {200, 1_700}, {300, 2_100}, {400, 2_300}, {500, 7_900}, {600, 7_900},
			{700, 7_900}, {800, 7_900}, {900, 12_600}, {1000, 12_600}, {1100, 71_500}, {1200, 69_100},
		},
		Bound:   210_100,
		Flat:    990,
		Spouses: 19,
		Share:   5,
	},
}

// schaffhausenMultipliers is the canton's multiplier in hundredths of a percent of the simple tax: 76 percent for
// 2026 (Kantonsrat, 17 November 2025).
var schaffhausenMultipliers = map[int]int64{2026: 76_00}

// schaffhausenRates is the multipliers of Schaffhausen's municipalities and parishes: Kantonale Steuerverwaltung,
// "Steuerfüsse 2026".
var schaffhausenRates = multipliersOf("sh_")

// schaffhausenSimple is the simple tax on the capital benefits of one tax year, in Rappen: StG Art. 40 para. 1 taxes
// them apart with a full yearly tax, para. 2 takes a fifth of art. 38's tariff, para. 3 grants no deductions. The
// tariff's rate is that of the amount, or of the amount divided by 1.9 for spouses and a parent taxed alone (Art. 38
// para. 2), applied to the whole amount; no source rounds.
func schaffhausenSimple(amount int64, married bool, year int) int64 {
	t := schaffhausenTariffs[edition(schaffhausenTariffs, year)]
	income := amount * 100
	if married {
		income = income * 10 / t.Spouses
	}
	if income <= 0 {
		return 0
	}
	if income > t.Bound*100 {
		return amount * 100 * t.Flat / scale / t.Share
	}
	return mulDiv(amount*100, progressive(income, t.Steps), income) / scale / t.Share
}

// schaffhausen is the canton's, the municipality's and the churches' tax on the capital benefits of one tax year, in
// Rappen: the simple tax times each one's multiplier (Art. 2). Benefits of one tax period, those of both spouses too,
// are added up (SHR 641.111 § 30).
func schaffhausen(amount int64, married bool, year int, m *Multipliers, confessions []string) (canton, municipality, church int64) {
	simple := schaffhausenSimple(amount, married, year)
	canton = times(simple, schaffhausenMultipliers[edition(schaffhausenMultipliers, year)])
	if m == nil {
		return canton, 0, 0
	}
	return canton, times(simple, m.Municipality), churches(simple, m, confessions)
}
