package tax

// The canton of Vaud. Source throughout: Loi sur les impôts directs cantonaux (LI), BLV 642.11, as in force from
// 1 May 2026, read 10 December 2026.

// vaudTariffs is the tariff of LI art. 47 for each tax year, as indexed (art. 60): the bounds printed in the act
// are those before indexing. 2026: Administration cantonale des impôts, "Barème de l'impôt sur le revenu 2026,
// coefficient 100 %", and the same bounds in the Federal Tax Administration's sheet on the canton ("montants
// indexés pour l'année fiscale 2026", February 2026). Each line is the rate on what lies above the line before, up
// to the bound.
var vaudTariffs = map[int][]slice{
	2026: upTo(
		bound{100, 1_600}, bound{200, 3_400}, bound{300, 5_100}, bound{400, 8_300}, bound{500, 11_900},
		bound{600, 15_100}, bound{700, 23_600}, bound{800, 40_500}, bound{900, 57_200}, bound{1000, 74_400},
		bound{1100, 91_200}, bound{1200, 108_100}, bound{1250, 135_000}, bound{1300, 162_000},
		bound{1350, 192_500}, bound{1400, 223_000}, bound{1450, 256_000}, bound{1500, 291_700}, bound{1550, 0},
	),
}

// vaudCoefficients is the canton's yearly coefficient in hundredths of a percent of the base tax (LI art. 2):
// 155 percent for 2026, Loi sur l'impôt 2026 of 1 October 2024, art. 2. The cut of 5 percent for 2026 leaves out
// the tax of art. 49 (Loi sur la réduction de l'impôt sur le revenu des personnes physiques, BLV 642.12, art. 4
// para. 2).
//
// From 2027 the canton's tax, the one of art. 49 by name, is cut by 12 percent: initiative accepted on
// 27 September 2026. It is not in before the act, the coefficient and the indexed tariff of 2027 are published.
var vaudCoefficients = map[int]int64{2026: 155_00}

// LI art. 43 para. 2 let. b: the parts of spouses living together, in tenths. Art. 49 para. 4 gives them the
// quotient of spouses without children, whether they have any or not; of a parent taxed alone (let. c: 1.3) it says
// nothing, and such a parent is worked out with one part.
const vaudSpouses = 18

// vaudRates is the coefficients of Vaud's communes: Statistique Vaud, "Taux d'imposition de 1990 à 2026, par
// commune" (T22.18), the sum of the commune's tax and its earmarked ones. There is no church tax: the canton and
// the communes bear the churches' costs (Loi sur les relations entre l'Etat et les Eglises reconnues de droit
// public, BLV 180.05, art. 13).
var vaudRates = multipliersOf("vd_")

// vaudBase is the base tax on the capital benefits of one tax year, in Rappen. LI art. 49 para. 2: at rates that
// are a fifth of those of art. 47; para. 3: no deductions; para. 4: spouses' benefits are added up to find the
// rate. Art. 43 para. 1: the rate is that of the amount divided by the parts; art. 46: what goes beyond whole
// hundreds of francs is dropped, of the amount and of the one that sets the rate. No text says how the fifth is
// taken: here the benefit is taxed at a fifth of the rate of art. 47, which is what the canton's tariff for the tax
// at source on capital benefits comes to.
func vaudBase(amount int64, married bool, year int) int64 {
	tariff := vaudTariffs[edition(vaudTariffs, year)]
	taxed := whole100(amount * 100)
	forRate := taxed
	if married {
		forRate = whole100(taxed * 10 / vaudSpouses)
	}
	if forRate == 0 {
		return 0
	}
	return mulDiv(taxed, progressive(forRate, tariff), forRate) / scale / 5
}

// vaud is the canton's and the commune's tax on the capital benefits of one tax year, in Rappen: the base tax
// times the canton's coefficient, and times the commune's (Loi sur les impôts communaux, BLV 650.11, art. 5 and 6).
func vaud(amount int64, married bool, year int, m *Multipliers, _ []string) (canton, municipality, church int64) {
	base := vaudBase(amount, married, year)
	canton = times(base, vaudCoefficients[edition(vaudCoefficients, year)])
	if m == nil {
		return canton, 0, 0
	}
	return canton, times(base, m.Municipality), 0
}
