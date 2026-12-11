package tax

// The canton of Glarus. Source throughout: Steuergesetz (StG) of 7 May 2000, GS VI C/1/1, as it stands from 1 January
// to 31 December 2026, read 11 December 2026; Wegleitung zur Steuererklärung 2026 for the adding up of one year's
// benefits; Landsgemeinde of 4 May 2025 for the multiplier.

// glarusRates is StG Art. 36 para. 1: the simple tax on a capital benefit in hundredths of a percent, 4 percent for
// everyone. Para. 2 gives no deductions.
var glarusRates = map[int]int64{2026: 400}

// glarusMultipliers is the canton's multiplier in hundredths of a percent of the simple tax: 58 percent and the
// building tax of 1.7 (Art. 2, 129 ff.), together 59.7 percent for 2026. Landsgemeinde of 4 May 2025: "Der
// Steuerfuss für das Jahr 2026 wird auf 58 Prozent der einfachen Steuer, der Bausteuerzuschlag auf 1.7 Prozent der
// einfachen Steuer … festgesetzt."
var glarusMultipliers = map[int]int64{2026: 59_70}

// glarusMunicipal is the multipliers of Glarus's municipalities and parishes: Kantonale Steuerverwaltung, "Gemeinde-
// und Kirchensteuer 2026".
var glarusMunicipal = multipliersOf("gl_")

// glarus is the canton's, the municipality's and the churches' tax on the capital benefits of one tax year, in
// Rappen: a full yearly tax apart from all other income, without deductions (Art. 36 paras. 1 and 2), the simple tax
// times each one's multiplier (Art. 2; the building tax of Art. 129 ff. is part of the canton's and the
// municipality's). Benefits of one year are added up (Wegleitung 2026). Of a marriage of two confessions each church
// taxes half (Art. 208), which is what churches does.
func glarus(amount int64, _ bool, year int, m *Multipliers, confessions []string) (canton, municipality, church int64) {
	simple := amount * 100 * glarusRates[edition(glarusRates, year)] / scale
	canton = times(simple, glarusMultipliers[edition(glarusMultipliers, year)])
	if m == nil {
		return canton, 0, 0
	}
	return canton, times(simple, m.Municipality), churches(simple, m, confessions)
}
