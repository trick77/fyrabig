package tax

// The canton of Jura. Source throughout: Loi d'impôt (LI) of 26 May 1988, RSJU 641.11, as it stands on 1 January 2026,
// read 11 December 2026; Arrêté du Gouvernement of 24 February 2026 (RSJU 641.111.24) for the amounts of 2026.

// juraTariffs is LI art. 37 al. 2: the tax on a capital benefit in hundredths of a percent, 0.9 percent on the first
// 56 700 francs, 1.1 on the next 56 700 and 1.3 above for the married tariff (art. 35 al. 1), 1.1, 1.3 and 1.7 for the
// single one (al. 2). The act's 53 600 francs stand at 56 700 for 2026 by the Arrêté du Gouvernement of 24 February
// 2026 (RSJU 641.111.24). A parent taxed alone has the married tariff (the default in tax.go).
var juraTariffs = map[int]status{
	2026: {
		Married: []slice{{90, 56_700}, {110, 56_700}, {130, 0}},
		Single:  []slice{{110, 56_700}, {130, 56_700}, {170, 0}},
	},
}

// juraQuotity is the state's multiplier in hundredths of a percent of the simple tax: 2.85 units for 2026. Service des
// contributions, "Quotités d'impôt des communes et taux impôts 2026": "Quotité de l'Etat: 2,85".
var juraQuotity = map[int]int64{2026: 285_00}

// juraMunicipal is the quotities of Jura's communes and the church rates: Service des contributions, "Quotités
// d'impôt des communes et taux impôts 2026". No Christ Catholic church levies a tax.
var juraMunicipal = multipliersOf("ju_")

// jura is the canton's, the municipality's and the churches' tax on the capital benefits of one tax year, in Rappen:
// LI art. 37 al. 1 taxes them separately with a full yearly tax, al. 2 gives the two tariffs, al. 3 no deductions;
// times each one's multiplier (art. 2). Benefits of one year and of both spouses are added up (art. 50). The churches
// levy a percentage of the state's tax, not of the simple tax (Loi concernant les rapports entre les Eglises et
// l'Etat, RSJU 471.1, art. 17; of a marriage of two confessions each takes half, art. 19).
func jura(amount int64, married bool, year int, m *Multipliers, confessions []string) (canton, municipality, church int64) {
	t := juraTariffs[edition(juraTariffs, year)]
	simple := progressive(amount*100, t.of(married)) / scale
	canton = times(simple, juraQuotity[edition(juraQuotity, year)])
	if m == nil {
		return canton, 0, 0
	}
	return canton, times(simple, m.Municipality), churches(canton, m, confessions)
}
