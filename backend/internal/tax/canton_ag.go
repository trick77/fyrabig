package tax

// The canton of Aargau. Source throughout: Steuergesetz (StG) of 15 December 1998, SAR 651.100, as it stands on
// 1 January 2025 (the version in force), read 10 December 2026.

// aargauTariffs is the income tax tariff of StG § 43 para. 1 for each tax year, as adjusted for inflation: the
// figures printed in the act itself are out of date. 2026: Verordnung über die Anpassung des Steuergesetzes an die
// Teuerung (Progressionsverordnung 2025), SAR 651.135, § 1, as it stands on 1 January 2026; it holds from tax year
// 2025 on.
//
// A new § 43 was adopted on 23 June 2026 for 2027 and put to the vote on 29 November 2026. It is not in before it
// stands in the collection of laws.
var aargauTariffs = map[int][]slice{
	2026: {
		{0, 4_300}, {100, 3_800}, {200, 3_900}, {300, 4_200}, {400, 4_300}, {500, 5_200}, {600, 7_400},
		{700, 8_600}, {800, 9_600}, {850, 11_800}, {900, 11_700}, {950, 35_300}, {1000, 66_300},
		{1050, 176_300}, {1100, 0},
	},
}

// aargauMultipliers is the canton's own multiplier in hundredths of a percent of the simple tax: for 2026 the
// 100 percent the Grosser Rat set (StG § 2 para. 2) and the surcharge of 3 percent on the simple tax of natural
// persons (§ 57a). Kantonales Steueramt, "Steuerfüsse und Zinssätze, Natürliche Personen", 2001 to 2026.
var aargauMultipliers = map[int]int64{2026: 103_00}

// StG § 45 para. 1: capital payments from the second pillar and pillar 3a are taxed apart, at 30 percent of the
// tariff and at least at a rate of 1 percent. Para. 2: no deductions, and all of one year paid to a person alone
// or to people taxed together are taxed together.
const (
	aargauShare = 30 // percent
	aargauFloor = 1  // percent
)

// aargauRates is the multipliers of Aargau's municipalities and parishes: Kantonales Steueramt, "Verzeichnis der
// Gemeinde- und Kirchensteuerfüsse für das Jahr 2026".
var aargauRates = multipliersOf("ag_")

// aargauSimple is the simple cantonal tax on the capital benefits of one tax year, in Rappen. § 43 para. 2: for
// spouses the rate of half the amount (tariff B; single parents too, who are worked out as everyone else here,
// children not being asked for). Para. 3: what goes beyond whole hundreds of francs is not counted. The amounts
// of the tariff are cut to whole francs (Kantonales Steueramt, "Tarif für die Einkommenssteuer 2025", no. 5), and
// so is the yearly tax: its example for 220 000 francs gives 19 105 and 5 731 on tariff A, 15 776 and 4 732 on B.
func aargauSimple(amount int64, married bool, year int) int64 {
	tariff := aargauTariffs[edition(aargauTariffs, year)]
	base := whole100(amount * 100)
	var regular int64
	if married {
		regular = 2 * progressive(base/2, tariff) / scale
	} else {
		regular = progressive(base, tariff) / scale
	}
	yearly := regular / 100 * aargauShare / 100 // whole francs
	return max(yearly*100, base*aargauFloor/100)
}

// aargau is the canton's, the municipality's and the churches' tax on the capital benefits of one tax year, in
// Rappen: the simple tax times each one's multiplier (§ 2, § 155; church tax § 154, by the heads of a family of
// several confessions, which for a couple alone is one half each).
func aargau(amount int64, married bool, year int, m *Multipliers, confessions []string) (canton, municipality, church int64) {
	simple := aargauSimple(amount, married, year)
	canton = times(simple, aargauMultipliers[edition(aargauMultipliers, year)])
	if m == nil {
		return canton, 0, 0
	}
	return canton, times(simple, m.Municipality), churches(simple, m, confessions)
}
