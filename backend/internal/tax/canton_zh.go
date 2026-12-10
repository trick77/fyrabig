package tax

// The canton of Zurich. Source throughout: Steuergesetz (StG) of 8 June 1997, LS 631.1, consolidated text of
// 1 April 2026 (supplement 132) on zh.ch.

// band is one line of Zurich's income tax tariff: Percent on the next Width francs. The last band has no width.
type band struct {
	Percent int64
	Width   int64
}

// zurichTariff is StG § 35 for one tax year: para. 1 the basic tariff, para. 2 the tariff for married couples.
type zurichTariff struct {
	Single, Married []band
}

// zurichTariffs holds § 35 as it reads for each tax year. From 2026: Verordnung über den Ausgleich der kalten
// Progression bei der Einkommens- und Vermögenssteuer ab 1. Januar 2026 of 30 June 2025 (OS 80, 273).
var zurichTariffs = map[int]zurichTariff{
	2026: {
		Single: []band{
			{0, 7_000}, {2, 5_000}, {3, 4_800}, {4, 8_000}, {5, 9_700}, {6, 11_200}, {7, 13_100}, {8, 17_600},
			{9, 34_000}, {10, 33_700}, {11, 53_300}, {12, 69_300}, {13, 0},
		},
		Married: []band{
			{0, 14_100}, {2, 6_400}, {3, 8_100}, {4, 9_800}, {5, 11_200}, {6, 14_500}, {7, 32_200}, {8, 32_400},
			{9, 48_500}, {10, 57_900}, {11, 62_900}, {12, 72_600}, {13, 0},
		},
	},
}

// zurichMultipliers is the canton's own multiplier in percent of the simple state tax (StG § 2 para. 2: set by the
// Kantonsrat for two calendar years at a time). 95 for 2026 and 2027: zh.ch, "Aktuelle Gemeindesteuerfüsse", read
// 10 December 2026.
var zurichMultipliers = map[int]int64{2026: 95, 2027: 95}

// StG § 37 para. 1: capital benefits from pension schemes are taxed apart at the rate that would hold if a yearly
// benefit of one twentieth of them were paid instead; the simple state tax is at least 2 percent. Para. 2: no
// social deductions. Benefits falling due in the same tax year are added up and taxed once (Weisung der
// Finanzdirektion, ZStB 22.1, no. 3), those of spouses together at the tariff for married couples (StG § 7
// paras. 1 to 1ter: registered partners stand as spouses; ZStB 22.1 no. 4).
const (
	zurichDivisor = 20
	zurichFloor   = 2 // percent
)

// zurichSimple is the simple state tax on the capital benefits of one tax year, in Rappen.
func zurichSimple(amount int64, married bool, year int) int64 {
	t := zurichTariffs[edition(zurichTariffs, year)]
	bands := t.Single
	if married {
		bands = t.Married
	}
	// The tax on a twentieth, times twenty, is the benefit taxed at the twentieth's rate. Worked out in one go so
	// that nothing is rounded on the way: a twentieth of a franc is 5 Rappen.
	rest := amount * 100 / zurichDivisor
	var tax int64
	for _, b := range bands {
		part := rest
		if b.Width > 0 && part > b.Width*100 {
			part = b.Width * 100
		}
		tax += part * b.Percent * zurichDivisor / 100
		rest -= part
	}
	return max(tax, amount*zurichFloor)
}

// zurich is the canton's, the municipality's and the churches' tax on the capital benefits of one tax year, in
// Rappen. Each is the simple state tax times its multiplier (StG § 2, and for the municipality and the parishes the
// multipliers they set themselves; § 190 para. 2: the municipality of residence when the benefit falls due).
func zurich(amount int64, married bool, year int, m *Multipliers, confessions []string) (canton, municipality, church int64) {
	simple := zurichSimple(amount, married, year)
	canton = simple * zurichMultipliers[edition(zurichMultipliers, year)] / 100
	if m == nil {
		return canton, 0, 0
	}
	// StG § 202: of a married couple each confession levies its church tax on one half.
	return canton, times(simple, m.Municipality), churches(simple, m, confessions)
}

// zurichRates is the multipliers of Zurich's municipalities and parishes: Statistisches Amt des Kantons Zürich,
// "Steuerfüsse der Zürcher Gemeinden", time series since 2012.
var zurichRates = multipliersOf("zh_")
