package tax

// The canton of Ticino. Sources: Legge tributaria (LT) of 21 June 1994, RL 640.100, as it stands on 1 January 2026,
// read 11 December 2026; Divisione delle contribuzioni, circolare 3/2009 "Modalità d'imposizione delle liquidazioni
// in capitale", with the ESTV's conversion table attached to it.

// ticinoBracket is one category of LT art. 35: the tax due at its upper bound, in Rappen, and the rate of the
// category, in thousandths of a percent. UpTo 0 is the last category, open upwards.
type ticinoBracket struct {
	UpTo   int64
	Tax    int64
	Margin int64
}

// ticinoTariffs is LT art. 35 para. 1 (single) and para. 2 (spouses, and whoever lives with children they support)
// for each tax year, adjusted for cold progression by decree: 2026 is the Decreto esecutivo of 7 October 2026 (BU 34,
// 9 October 2026, p. 330 f.), in force retroactively from 1 January 2026. The tax within a category is the tax due at
// the bound below plus the category's rate on what lies above it.
var ticinoTariffs = map[int]struct{ Single, Married []ticinoBracket }{
	2026: {
		Single: []ticinoBracket{
			{12_500, 20_00, 160}, {17_400, 276_40, 5_232}, {20_800, 478_65, 5_949}, {26_000, 682_65, 3_923},
			{30_100, 990_10, 7_499}, {39_900, 1_917_25, 9_461}, {52_700, 3_245_50, 10_377}, {58_100, 3_838_85, 10_988},
			{73_000, 5_597_05, 11_800}, {91_400, 7_730_95, 11_597}, {113_900, 10_536_60, 12_470},
			{227_800, 25_435_00, 13_080}, {380_600, 46_888_10, 14_040}, {0, 0, 14_000},
		},
		Married: []ticinoBracket{
			{20_400, 29_60, 145}, {24_800, 202_25, 3_923}, {28_200, 350_50, 4_360}, {33_100, 478_65, 2_616},
			{42_300, 839_60, 3_923}, {47_800, 1_199_30, 6_540}, {60_600, 2_203_85, 7_848}, {79_800, 4_146_05, 10_116},
			{90_400, 5_319_90, 11_074}, {122_600, 9_391_45, 12_645}, {141_000, 11_605_70, 12_034},
			{183_200, 17_052_10, 12_906}, {227_800, 23_196_85, 13_777}, {303_900, 34_080_35, 14_302},
			{761_400, 101_102_50, 14_650}, {0, 0, 14_000},
		},
	},
}

// ticinoAnnual is the ESTV's "Tabella per la conversione di prestazioni in capitale in rendite vitalizie" (edition
// for benefits received from 1 January 2006), attached to circolare 3/2009: the yearly pension, in Rappen, that
// 1000 francs of capital stand for, by age from 0 to 104, for a man and for a woman.
var ticinoAnnual = [105][2]int64{
	{2270, 2249}, {2279, 2257}, {2288, 2265}, {2298, 2274}, {2307, 2283},
	{2317, 2292}, {2327, 2302}, {2338, 2312}, {2349, 2322}, {2360, 2332},
	{2372, 2343}, {2384, 2355}, {2397, 2366}, {2410, 2378}, {2424, 2390},
	{2438, 2403}, {2452, 2416}, {2467, 2430}, {2483, 2444}, {2498, 2459},
	{2515, 2475}, {2531, 2490}, {2548, 2507}, {2566, 2524}, {2584, 2542},
	{2602, 2560}, {2622, 2579}, {2642, 2599}, {2663, 2619}, {2684, 2641},
	{2707, 2663}, {2731, 2686}, {2756, 2710}, {2782, 2734}, {2809, 2760},
	{2838, 2787}, {2868, 2815}, {2900, 2844}, {2933, 2874}, {2968, 2906},
	{3004, 2939}, {3043, 2973}, {3083, 3009}, {3126, 3046}, {3171, 3085},
	{3218, 3126}, {3268, 3168}, {3321, 3213}, {3377, 3260}, {3437, 3309},
	{3500, 3361}, {3566, 3416}, {3637, 3474}, {3711, 3535}, {3790, 3600},
	{3874, 3669}, {3962, 3741}, {4057, 3819}, {4157, 3902}, {4264, 3990},
	{4378, 4084}, {4500, 4185}, {4630, 4293}, {4769, 4409}, {4918, 4533},
	{5077, 4667}, {5248, 4812}, {5432, 4968}, {5629, 5138}, {5842, 5321},
	{6071, 5521}, {6317, 5738}, {6583, 5976}, {6871, 6236}, {7182, 6521},
	{7518, 6834}, {7882, 7178}, {8276, 7558}, {8703, 7978}, {9166, 8443},
	{9668, 8958}, {10213, 9530}, {10803, 10166}, {11444, 10872}, {12140, 11657},
	{12894, 12528}, {13712, 13493}, {14599, 14562}, {15558, 15741}, {16595, 17037},
	{17713, 18458}, {18917, 20008}, {20213, 21692}, {21606, 23514}, {23096, 25476},
	{24691, 27576}, {26399, 29816}, {28233, 32203}, {30211, 34740}, {32340, 37438},
	{34618, 40345}, {37035, 43416}, {39589, 46646}, {42280, 50029}, {45105, 53560},
}

// ticinoRateBounds is LT art. 38 para. 2: the rate is at least 2 and at most 3 percent, here in millionths.
const ticinoRateLow, ticinoRateHigh = 20_000, 30_000

// ticinoCoefficient is the canton's own multiplier in hundredths of a percent of the tax by the tariff: 100 percent,
// LT art. 1b para. 1 (the reduction of art. 300a ran from 2020 to 2023).
var ticinoCoefficient = map[int]int64{2026: 100_00}

// ticinoRates is the multipliers of Ticino's municipalities for natural persons: Divisione delle contribuzioni,
// "Moltiplicatori d'imposta comunale". The parishes levy their tax themselves, and no official list of their rates
// was found: the church tax is not on record (canton.unrecorded).
var ticinoRates = multipliersOf("ti_")

// ticinoTax is the tax of art. 35 on a yearly income in Rappen, in Rappen.
func ticinoTax(income int64, tariff []ticinoBracket) int64 {
	var below, taxBelow int64
	for _, b := range tariff {
		if b.UpTo == 0 || income <= b.UpTo*100 {
			return taxBelow + (income-below)*b.Margin/100_000
		}
		below, taxBelow = b.UpTo*100, b.Tax
	}
	return taxBelow
}

// ticinoAge is the row of the conversion table for an age, the table's ends for what lies beyond.
func ticinoAge(age int) int {
	return min(max(age, 0), len(ticinoAnnual)-1)
}

// ticino is the canton's and the municipality's tax on the capital benefits of one tax year, in Rappen. LT art. 38:
// taxed apart from other income with a full yearly tax, at the rate art. 35 would apply to the corresponding yearly
// benefit, at least 2 and at most 3 percent; para. 3: no social deductions. Circolare 3/2009, 5.2.3: each benefit is
// converted by its recipient's age and sex, the yearly benefits of spouses are added up (art. 8 para. 1) and the
// rate on their sum applies to the sum of the capital (examples 1 and 2). The circular shows the rate to four
// decimals of a percent; so does this. Age is the tax year less the year of birth: the day of the payout is not
// asked. The municipality levies its multiplier on the cantonal tax by the tariff (LT art. 276; Legge organica
// comunale art. 177).
func ticino(b []benefit, married bool, year int, m *Multipliers, _ []string) (canton, municipality, church int64) {
	var capital, annual int64
	for _, one := range b {
		sex := 0
		if one.female {
			sex = 1
		}
		capital += one.amount * 100
		annual += one.amount * ticinoAnnual[ticinoAge(one.age)][sex] / 1000
	}
	if capital == 0 {
		return 0, 0, 0
	}
	rate := int64(ticinoRateLow)
	if annual > 0 {
		t := ticinoTariffs[edition(ticinoTariffs, year)]
		tariff := t.Single
		if married {
			tariff = t.Married
		}
		tax := ticinoTax(annual, tariff)
		rate = min(max((tax*1_000_000+annual/2)/annual, ticinoRateLow), ticinoRateHigh)
	}
	simple := capital * rate / 1_000_000
	canton = times(simple, ticinoCoefficient[edition(ticinoCoefficient, year)])
	if m == nil {
		return canton, 0, 0
	}
	return canton, times(simple, m.Municipality), 0
}
