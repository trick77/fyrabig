package tax

// The canton of Geneva. Source throughout: Loi sur l'imposition des personnes physiques (LIPP), rs/GE D 3 08, as
// last changed on 1 January 2026 (silgeneve.ch), read 10 December 2026.

// genevaTariffs is the tariff of LIPP art. 41 para. 1 for each tax year, as indexed (art. 67): the one printed in
// the act itself is not. Règlement relatif à la compensation des effets de la progression à froid (RCEPF),
// rs/GE D 3 08.05, art. 17: for 2026 the one of 8 October 2025, for 2027 the one of 14 October 2026. Each line is
// the rate on what lies above the line before, up to the bound.
var genevaTariffs = map[int][]slice{
	2026: upTo(
		bound{0, 18_700}, bound{730, 22_530}, bound{820, 24_784}, bound{910, 27_036}, bound{1000, 29_290},
		bound{1090, 34_922}, bound{1130, 39_428}, bound{1230, 43_935}, bound{1280, 48_441}, bound{1320, 77_730},
		bound{1420, 127_297}, bound{1500, 171_231}, bound{1560, 193_762}, bound{1580, 277_125},
		bound{1600, 295_150}, bound{1680, 415_688}, bound{1760, 651_131}, bound{1800, 0},
	),
	2027: upTo(
		bound{0, 18_785}, bound{730, 22_633}, bound{820, 24_896}, bound{910, 27_159}, bound{1000, 29_423},
		bound{1090, 35_081}, bound{1130, 39_607}, bound{1230, 44_134}, bound{1280, 48_661}, bound{1320, 78_083},
		bound{1420, 127_876}, bound{1500, 172_010}, bound{1560, 194_643}, bound{1580, 278_385},
		bound{1600, 296_491}, bound{1680, 417_577}, bound{1760, 654_090}, bound{1800, 0},
	),
}

// What is levied on the base tax, in hundredths of a percent of it. Standing laws, not yearly ones:
//   - 47.5 cantonal centimes per franc, and one more for care at home: Loi sur les centimes additionnels cantonaux
//     (LCACant), rs/GE D 3 07, art. 2 paras. 1 and 2;
//   - less 12 percent of the income tax without the communal centimes: Loi sur la diminution de l'impôt sur le
//     revenu des personnes physiques (LDIRPP), rs/GE D 3 06, art. 1. The tax office takes them off the base tax and
//     the 47.5 centimes, not off the centime for care at home ("Calculette IPC 2026" of the Administration fiscale
//     cantonale); its tariffs for the tax at source on capital benefits bear that out.
const (
	genevaCentimes = 47_50
	genevaCare     = 1_00
	genevaCut      = 12_00
)

// genevaRates is the centimes of Geneva's communes: the canton's office for the communes, "Taux de centimes additionnels"
// 2018 to 2026, as approved by the Conseil d'Etat (ArCA-2026, rs/GE D 3 05.30). There is no church tax: what the
// churches receive is a gift, collected apart (Loi sur la laïcité de l'Etat, rs/GE A 2 75, art. 5).
var genevaRates = multipliersOf("ge_")

// round5 is num/den Rappen rounded to five, as the tax office's calculator does after each step. No act says so.
// The fraction is rounded, not what is left of it after cutting to whole Rappen.
func round5(num, den int64) int64 {
	return (2*num + 5*den) / (10 * den) * 5
}

// levied is a share of the base tax, given in hundredths of a percent, rounded to five Rappen.
func levied(base, share int64) int64 {
	return round5(base*share, 10_000)
}

// genevaBase is the base tax on the capital benefits of one tax year, in Rappen. LIPP art. 45 para. 2: at the rate
// that is a fifth of the tariff of art. 41; para. 3: the benefits of one year and of both spouses are added up,
// art. 41 paras. 2 to 4 reserved, so spouses pay the rate of half the sum (single parents too, who are worked out
// as everyone else here, children not being asked for); para. 4: no social deductions.
func genevaBase(amount int64, married bool, year int) int64 {
	tariff := genevaTariffs[edition(genevaTariffs, year)]
	sum := amount * 100
	// The sum at the rate of its half is twice the tax on the half.
	var full int64
	if married {
		full = 2 * progressive(sum/2, tariff)
	} else {
		full = progressive(sum, tariff)
	}
	return round5(full, scale*5)
}

// geneva is the canton's and the commune's tax on the capital benefits of one tax year, in Rappen. The commune's
// centimes are levied on the whole base tax: sharing it with a commune of work (LCP, rs/GE D 3 05, art. 295A)
// concerns property, businesses and earned income.
func geneva(amount int64, married bool, year int, m *Multipliers, _ []string) (canton, municipality, church int64) {
	base := genevaBase(amount, married, year)
	centimes := levied(base, genevaCentimes)
	canton = base + centimes - levied(base+centimes, genevaCut) + levied(base, genevaCare)
	if m == nil {
		return canton, 0, 0
	}
	return canton, levied(base, m.Municipality), 0
}
