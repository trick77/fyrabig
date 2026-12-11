package tax

// The canton of Uri. Source throughout: Gesetz über die direkten Steuern im Kanton Uri (StG) of 26 September 2010,
// RB 3.2211, as it stands from 1 January to 31 December 2026, read 11 December 2026; Amt für Steuern, Merkblatt
// "Berufliche Vorsorge und gebundene Selbstvorsorge" of 1 January 2026 for the adding up of one year's benefits.

// uriRates is StG Art. 45 para. 2: the simple tax on a capital benefit in hundredths of a percent, 1.9 percent for the
// canton, 1.9 for the municipality and 0.5 for the churches; one rate whatever the household. Para. 3 gives no social
// deductions.
var uriRates = map[int]struct{ Canton, Municipality, Church int64 }{
	2026: {Canton: 190, Municipality: 190, Church: 50},
}

// uriMultipliers is the canton's own multiplier in hundredths of a percent of the simple tax (Art. 2 para. 5): 100
// percent for 2026. Amt für Steuern, "Steuersätze 2026 für die Kantons- und Gemeindesteuern der natürlichen Personen".
var uriMultipliers = map[int]int64{2026: 100_00}

// uriMunicipal is the multipliers of Uri's municipalities and of the Roman Catholic parishes: Amt für Steuern,
// "Steuersätze 2026 für die Kantons- und Gemeindesteuern der natürlichen Personen". The Reformed Landeskirche levies
// one rate for the whole canton; Uri has no Christ Catholic church.
var uriMunicipal = multipliersOf("ur_")

// uri is the canton's, the municipality's and the churches' tax on the capital benefits of one tax year, in Rappen:
// a full yearly tax apart from all other income, without the social deductions (Art. 45 paras. 1 and 3), the simple
// tax times each one's multiplier (Art. 2 para. 5). Benefits of one year and of both spouses are added up (Merkblatt,
// "Kapitalbezüge").
func uri(amount int64, _ bool, year int, m *Multipliers, confessions []string) (canton, municipality, church int64) {
	rates := uriRates[edition(uriRates, year)]
	canton = times(amount*100*rates.Canton/scale, uriMultipliers[edition(uriMultipliers, year)])
	if m == nil {
		return canton, 0, 0
	}
	return canton, times(amount*100*rates.Municipality/scale, m.Municipality),
		churches(amount*100*rates.Church/scale, m, confessions)
}
