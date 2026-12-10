package tax

// The canton of Bern. Source throughout: Steuergesetz (StG) of 21 May 2000, BSG 661.11, as it stands on
// 1 January 2026 (belex.sites.be.ch), read 10 December 2026.

// bernTariffs is StG Art. 44 for each tax year: para. 2 for married couples, para. 3 for everyone else, the simple
// tax in percent on slices of the capital benefit. 2026: amendment of 26 March 2025 (BAG 25-025). The text as it
// stands on 1 January 2027 reads the same: no adjustment for 2027, inflation having been nil (Steuerverwaltung,
// TaxInfo "Kein Ausgleich der kalten Progression per 2027").
//
// Para. 2 holds for single parents too; children are not asked for, so they are worked out as everyone else.
var bernTariffs = map[int]status{
	2026: {
		Married: []slice{
			{65, 55_400}, {90, 55_400}, {115, 110_800}, {130, 110_800}, {150, 221_500}, {180, 332_300},
			{190, 553_900}, {200, 0},
		},
		Single: []slice{
			{65, 27_700}, {85, 27_700}, {110, 55_400}, {115, 55_400}, {130, 110_800}, {160, 166_200},
			{185, 276_900}, {190, 553_900}, {200, 0},
		},
	},
}

// bernMultipliers is the canton's own multiplier (Steueranlage, StG Art. 2 and 3: set by the Grosser Rat with the
// budget) in hundredths of a percent of the simple tax: 2.975 for 2026, 2.93 for 2027. Steuerverwaltung des Kantons
// Bern, "Steueranlagen Kanton Bern seit 1991", read 10 December 2026.
var bernMultipliers = map[int]int64{2026: 297_50, 2027: 293_00}

// StG Art. 44 para. 4: capital benefits below 5300 francs are free of tax, and those of one year are added up.
// Para. 5: what goes beyond whole hundreds of francs is not counted.
const bernFree = 5_300

// bernTaxable is what Bern taxes of one year's benefits. For spouses the limit holds "für jeden Ehepartner einzeln,
// auf seine Kapitalleistung bezogen" (Steuerverwaltung, TaxInfo "Berufliche Vorsorge", read 10 December 2026): what
// one of them draws below it stays out of the sum. Neither the act nor TaxInfo says whether one person's several
// small benefits each stay free; here a person's benefits of the year count together, as para. 4 adds them up.
func bernTaxable(byPerson []int64) int64 {
	var sum int64
	for _, amount := range byPerson {
		if amount >= bernFree {
			sum += amount
		}
	}
	return sum
}

// bernRates is the multipliers of Bern's municipalities and parishes: Steuerverwaltung des Kantons Bern,
// "Steueranlagen der Gemeinden von 1983 bis 2026" (gemeindeanlagen_de_fr.xlsx).
var bernRates = multipliersOf("be_")

// bern is the canton's, the municipality's and the churches' tax on the capital benefits of one tax year, in Rappen:
// the simple tax times each one's multiplier (StG Art. 2 para. 2, Art. 250; Kirchensteuergesetz, BSG 415.0,
// Art. 11 and 12). No social deductions (Art. 44 para. 1); spouses' benefits together at the tariff of para. 2
// (Art. 10; registered partners Art. 10a para. 2).
func bern(amount int64, married bool, year int, m *Multipliers, confessions []string) (canton, municipality, church int64) {
	if amount < bernFree {
		return 0, 0, 0
	}
	tariff := bernTariffs[edition(bernTariffs, year)].of(married)
	simple := progressive(whole100(amount*100), tariff) / scale
	canton = times(simple, bernMultipliers[edition(bernMultipliers, year)])
	if m == nil {
		return canton, 0, 0
	}
	return canton, times(simple, m.Municipality), churches(simple, m, confessions)
}
