package tax

// The canton of Neuchâtel. Source throughout: Loi sur les contributions directes (LCdir) of 21 March 2000, RSN 631.0,
// as it stands on 1 January 2026, read 11 December 2026; Décret fixant les coefficients (RSN 631.00) for 124 percent
// in 2025 and 2026; Service des contributions, Instructions générales, for the adding up of one year's benefits.

// neuchatelBracket is one category of LCdir art. 40bquater: the tax due at its upper bound, in Rappen, and the rate of
// the category, in ten-thousandths of a percent. UpTo 0 is the last category, open upwards.
type neuchatelBracket struct {
	UpTo int64
	Tax  int64
	Rate int64
}

// neuchatelTariffs is LCdir art. 40bquater for the tax periods 2024 to 2026, the amount above 412 000 at 13.86 percent;
// edition serves later years with it. The tax within a category is the tax due at the bound below plus the category's
// rate on what lies above it.
var neuchatelTariffs = map[int]struct {
	Brackets                []neuchatelBracket
	Quarter, Floor, Spouses int64
}{
	2024: {
		Brackets: []neuchatelBracket{
			{7_700, 0, 0}, {10_300, 5_100, 19_800}, {15_500, 25_700, 39_600}, {20_600, 66_100, 79_200},
			{30_900, 184_400, 114_840}, {41_200, 305_800, 117_810}, {51_500, 431_200, 121_770},
			{61_800, 561_700, 126_720}, {72_100, 697_300, 131_670}, {82_400, 838_000, 136_620},
			{92_700, 982_800, 140_580}, {103_000, 1_130_700, 143_550}, {113_300, 1_281_600, 146_520},
			{123_600, 1_435_600, 149_490}, {133_900, 1_592_600, 152_460}, {144_200, 1_750_700, 153_450},
			{154_500, 1_909_700, 154_440}, {164_800, 2_069_800, 155_430}, {175_100, 2_232_000, 157_410},
			{185_400, 2_396_100, 159_390}, {195_700, 2_561_300, 160_380}, {206_000, 2_726_500, 160_380},
			{309_000, 4_103_100, 133_650}, {412_000, 5_505_200, 136_125}, {0, 0, 138_600},
		},
		Quarter: 4,
		Floor:   250,
		Spouses: 52,
	},
}

// neuchatelCoefficients is the canton's coefficient in hundredths of a percent of the base tax: 124 percent for 2026
// (Décret fixant les coefficients, RSN 631.00, for 2025 and 2026).
var neuchatelCoefficients = map[int]int64{2026: 124_00}

// neuchatelRates is the coefficients of Neuchâtel's communes: Service des contributions, "Coefficients et barèmes".
// The churches are financed by a voluntary contribution (Concordat, RSN 181.10, art. 7): there is no church tax.
var neuchatelRates = multipliersOf("ne_")

// neuchatelTax is the base tax of art. 40bquater on a yearly income in Rappen, in Rappen.
func neuchatelTax(income int64, tariff []neuchatelBracket) int64 {
	var below, taxBelow int64
	for _, b := range tariff {
		if b.UpTo == 0 || income <= b.UpTo*100 {
			return taxBelow + (income-below)*b.Rate/1_000_000
		}
		below, taxBelow = b.UpTo*100, b.Tax
	}
	return taxBelow
}

// neuchatelSimple is the simple tax on the capital benefits of one tax year, in Rappen: LCdir art. 42 taxes them apart
// with a full yearly tax at a quarter of the rate of art. 40bquater, at least 2.5 percent, without deductions. The
// amount is cut to whole hundreds of francs (art. 40bquater para. 4); the rate's income is the amount, for spouses 52
// percent of it (para. 3). The Service des contributions' Instructions générales name married people alone ("Pour les
// personnes mariées …"), and art. 42 lit. c grants "aucune réduction supplémentaire du taux": a parent taxed alone
// gets the single rate, not the spouses' (canton.spousesOnly).
func neuchatelSimple(amount int64, married bool, year int) int64 {
	t := neuchatelTariffs[edition(neuchatelTariffs, year)]
	taxed := whole100(amount * 100)
	income := taxed
	if married {
		income = taxed * t.Spouses / 100
	}
	floor := taxed * t.Floor / 10_000
	if income <= 0 {
		return floor
	}
	return max(mulDiv(taxed, neuchatelTax(income, t.Brackets), income)/t.Quarter, floor)
}

// neuchatel is the canton's and the municipality's tax on the capital benefits of one tax year, in Rappen: the simple
// tax times the canton's coefficient and the commune's (LCdir art. 267 and 268). There is no church tax.
func neuchatel(amount int64, married bool, year int, m *Multipliers, _ []string) (canton, municipality, church int64) {
	simple := neuchatelSimple(amount, married, year)
	canton = times(simple, neuchatelCoefficients[edition(neuchatelCoefficients, year)])
	if m == nil {
		return canton, 0, 0
	}
	return canton, times(simple, m.Municipality), 0
}
