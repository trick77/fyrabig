// Package pension compares drawing a pension fund's retirement benefit as a pension, as capital, or as a mix of
// both. It works on the figures of the household's own pension fund statement: no rate or limit of pension law is
// in here. All amounts are whole francs before taxes.
package pension

// Person is what one person's pension fund statement projects.
type Person struct {
	// Age is the age the statement projects the figures for.
	Age int `json:"age"`
	// Capital is the projected retirement savings at that age, Pension the yearly pension the fund would pay from
	// them.
	Capital int64 `json:"capital"`
	Pension int64 `json:"pension"`
}

// Complete tells whether everything needed to compare is given; a field still at zero is one not entered yet.
func (p *Person) Complete() bool {
	return p != nil && p.Age > 0 && p.Capital > 0 && p.Pension > 0
}

// Inputs is what the household entered. It is stored with the profile.
type Inputs struct {
	Me      *Person `json:"me,omitempty"`
	Partner *Person `json:"partner,omitempty"`
	// Share is the part of the savings drawn as capital in the mixed variant, in percent.
	Share int `json:"share"`
	// Return is the yearly return the household assumes on capital it has drawn, in basis points (150 = 1.5 %).
	Return int `json:"return"`
}

// Variant is one way of drawing the benefit.
type Variant struct {
	// Share is the part drawn as capital, in percent.
	Share int `json:"share"`
	// Pension is what the fund pays per year, Capital what it pays out once.
	Pension int64 `json:"pension"`
	Capital int64 `json:"capital"`
	// Lasts says how far the capital goes when each year the pension given up for it is taken out of it: the age at
	// which it no longer covers a full year. 0 without capital, and when it never runs out (Forever).
	Lasts   int  `json:"lasts"`
	Forever bool `json:"forever"`
}

// PersonResult is one person's variants: all pension, the mix, all capital.
type PersonResult struct {
	// Rate is the pension per year as a part of the savings, in basis points (680 = 6.8 %): the fund's conversion
	// rate as its own figures imply it.
	Rate     int       `json:"rate"`
	Variants []Variant `json:"variants"`
}

// Total is a variant summed over both persons.
type Total struct {
	Share   int   `json:"share"`
	Pension int64 `json:"pension"`
	Capital int64 `json:"capital"`
}

// Result is the comparison. A person whose figures are not complete has none; Household is there once both have.
type Result struct {
	Me        *PersonResult `json:"me,omitempty"`
	Partner   *PersonResult `json:"partner,omitempty"`
	Household []Total       `json:"household,omitempty"`
}

// maxAge ends the year-by-year run: capital that still covers a full year then is reported as never running out.
// A guard for the loop, far beyond any lifetime, not a figure of law or statistics.
const maxAge = 150

// Compare works out the variants for everyone whose figures are complete.
func Compare(in Inputs) Result {
	var res Result
	if in.Me.Complete() {
		res.Me = person(*in.Me, in.Share, in.Return)
	}
	if in.Partner.Complete() {
		res.Partner = person(*in.Partner, in.Share, in.Return)
	}
	if res.Me != nil && res.Partner != nil {
		for i, v := range res.Me.Variants {
			w := res.Partner.Variants[i]
			res.Household = append(res.Household, Total{
				Share:   v.Share,
				Pension: v.Pension + w.Pension,
				Capital: v.Capital + w.Capital,
			})
		}
	}
	return res
}

func person(p Person, share, ret int) *PersonResult {
	res := &PersonResult{Rate: int(divRound(p.Pension*10000, p.Capital))}
	for _, s := range []int{0, share, 100} {
		res.Variants = append(res.Variants, variant(p, s, ret))
	}
	return res
}

func variant(p Person, share, ret int) Variant {
	// The pension given up is rounded once and the rest stays a pension, so the two always add up to the whole.
	given := divRound(p.Pension*int64(share), 100)
	v := Variant{
		Share:   share,
		Pension: p.Pension - given,
		Capital: divRound(p.Capital*int64(share), 100),
	}
	v.Lasts, v.Forever = lasts(p.Age, v.Capital, given, ret)
	return v
}

// lasts runs the capital year by year from age on: at the start of each year the amount is taken out, what remains
// earns the return until the next. It answers the first age at which a full amount is no longer there, or forever
// when the capital stops shrinking or outlasts maxAge.
func lasts(age int, capital, amount int64, ret int) (int, bool) {
	if capital <= 0 || amount <= 0 {
		return 0, false
	}
	// In centimes, so a year's return below a franc is not lost to rounding.
	balance, out := capital*100, amount*100
	for ; age < maxAge; age++ {
		if balance < out {
			return age, false
		}
		before := balance
		balance -= out
		balance += balance * int64(ret) / 10000
		if balance >= before {
			return 0, true
		}
	}
	return 0, true
}

// divRound divides two non-negative numbers, rounding half up.
func divRound(a, b int64) int64 {
	return (a + b/2) / b
}
