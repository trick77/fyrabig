package tax

import "math/big"

// The canton of Solothurn. Source throughout: Gesetz über die Staats- und Gemeindesteuern (BGS 614.11) of 1 December
// 1985, as it stands on 1 January 2025 and in force in 2026, read 11 December 2026; Steuerverordnung Nr. 20 (BGS
// 614.159.20) § 1bis for the steps from 1 January 2026; Vollzugsverordnung (BGS 614.12) § 4 para. 1 for the rate's
// seven decimals; Solothurner Steuerbuch § 44 Nr. 1 for the official example; Kantonsrat of 17 December 2025 (SGB
// 0214/2025) for the multiplier of 104 percent.

// solothurnTariff is StV 20 § 1bis: the income tariff's slices, the bound above which the whole income is taxed at
// Flat, and Art. 44 para. 2's divisor 1.9 for spouses and single parents (19 tenths).
type solothurnTariff struct {
	Steps []slice
	Bound int64
	Flat  int64
}

// solothurnTariffs is the income tariff of § 44 para. 1 as StV 20 § 1bis reads it from 1 January 2026. Above 319 900
// francs the whole income is taxed at 10.5 percent.
var solothurnTariffs = map[int]solothurnTariff{
	2026: {
		Steps: []slice{
			{0, 12_400}, {450, 4_100}, {500, 4_100}, {650, 3_100}, {800, 2_100}, {900, 3_100}, {950, 11_300},
			{1000, 15_500}, {1050, 45_400}, {1150, 218_800},
		},
		Bound: 319_900,
		Flat:  1050,
	},
}

// solothurnMultipliers is the canton's multiplier in hundredths of a percent of the simple tax: 104 percent for 2026.
var solothurnMultipliers = map[int]int64{2026: 104_00}

// solothurnRates is the multipliers of Solothurn's municipalities and parishes: Amt für Gemeinden, "Statistische
// Mitteilung Steuern und Gebühren 2026", V3.0.
var solothurnRates = multipliersOf("so_")

// solothurnDivisors is § 44 para. 2: the rate-setting income is divided by 1.9 for spouses living together and for a
// parent taxed alone, in tenths.
const solothurnSpouses = 19

// solothurnIncome is the simple tax of § 44 on an income in francs, in Rappen: the rate is the tariff tax divided by
// the rate-setting income (the income, or a spouse's income divided by 1.9), rounded to seven decimals of a percent
// (Vollzugsverordnung § 4 para. 1); the tax is the income times that rate.
func solothurnIncome(amount int64, married bool, year int) int64 {
	t := solothurnTariffs[edition(solothurnTariffs, year)]
	amount *= 100 // francs to Rappen
	income := new(big.Rat).SetInt64(amount)
	if married {
		income.Quo(income, big.NewRat(solothurnSpouses, 10))
	}
	if income.Sign() == 0 {
		return 0
	}
	rate := new(big.Rat)
	if income.Cmp(new(big.Rat).SetInt64(t.Bound*100)) >= 0 {
		rate.SetFrac64(t.Flat, 10_000)
	} else {
		rate.Quo(solothurnTariffTax(income, t.Steps), income)
	}
	scaled := new(big.Int).Mul(rate.Num(), big.NewInt(1_000_000_000))
	scaled.Lsh(scaled, 1)
	scaled.Add(scaled, rate.Denom())
	scaled.Quo(scaled, new(big.Int).Lsh(rate.Denom(), 1))
	return mulDiv(amount, scaled.Int64(), 1_000_000_000)
}

// solothurnTariffTax is the income tariff's tax on a rate-setting income in Rappen, in Rappen.
func solothurnTariffTax(income *big.Rat, steps []slice) *big.Rat {
	tax := new(big.Rat)
	remaining := new(big.Rat).Set(income)
	for _, s := range steps {
		part := new(big.Rat).Set(remaining)
		if s.Width > 0 {
			if width := new(big.Rat).SetInt64(s.Width * 100); remaining.Cmp(width) > 0 {
				part.Set(width)
			}
		}
		part.Mul(part, big.NewRat(s.Rate, 10_000))
		tax.Add(tax, part)
		if s.Width > 0 {
			remaining.Sub(remaining, new(big.Rat).SetInt64(s.Width*100))
		}
		if remaining.Sign() <= 0 {
			break
		}
	}
	return tax
}

// solothurn is the canton's, the municipality's and the churches' tax on the capital benefits of one tax year, in
// Rappen: § 47 para. 1 taxes them apart, para. 2 takes a quarter of the income tax of § 44 for the sum of one year's
// benefits, para. 3 grants no deductions. The municipality and the churches levy on the simple tax by their
// multipliers (para. 4). Of a marriage of two confessions each church takes half (§ 249 para. 3); the thirds with
// children are not modelled.
func solothurn(amount int64, married bool, year int, m *Multipliers, confessions []string) (canton, municipality, church int64) {
	simple := solothurnIncome(amount, married, year) / 4
	canton = times(simple, solothurnMultipliers[edition(solothurnMultipliers, year)])
	if m == nil {
		return canton, 0, 0
	}
	return canton, times(simple, m.Municipality), churches(simple, m, confessions)
}
