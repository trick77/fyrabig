// Package ahv works out what drawing the AHV retirement pension earlier or later does to it, and what a couple's two
// pensions come to under the ceiling. It starts from the monthly pension the compensation office's forecast
// (Rentenvorausberechnung) names for the reference age: nothing here derives a pension from incomes.
//
// Every rule and figure carries its source. The laws were read in the consolidated editions of 1 January 2026 and
// 1 January 2027 on fedlex.admin.ch (AHVG, SR 831.10; AHVV, SR 831.101; ATSG, SR 830.1), the worked examples in the
// AHV/IV leaflets 3.01 and 3.04 of 1 January 2026. All amounts are whole francs a month, before taxes.
package ahv

import (
	"fmt"
	"time"
)

// Reference ages in months. AHVG Art. 21 para. 1: 65 for everyone. Transitional provisions of the amendment of
// 17 December 2021 (AHV 21), letter a: 64 for women born up to 1960, then three months more per year of birth, 65
// from 1964.
const (
	referenceAge = 65 * 12
	formerAge    = 64 * 12
)

// The transitional generation, AHVG Art. 34bis para. 2 and 3: women born 1961 to 1969. They draw early from 62 at
// rates of their own that depend on their average income (Art. 40c, AHVV Art. 56quater), and get a supplement when
// they do not (Art. 34bis). Neither follows from the forecast's pension, so nothing but the pension at the
// reference age is worked out for them.
const (
	transitionFrom = 1961
	transitionTo   = 1969
)

// Spans of the flexible draw. AHVG Art. 40 para. 1: early from the completed 63rd year, to the start of any month.
// Art. 39 para. 1: deferred by at least one and at most five years, callable to the start of any month.
const (
	MaxEarly = 24
	MinLate  = 12
	MaxLate  = 60
)

// reductions are the rates for drawing early, in per mille of the pension, by months drawn early. AHVV Art. 56bis
// para. 1, in force since 1 January 2024, unchanged in the edition of 1 January 2027.
//
// AHVG Art. 40a para. 3 lowers them by 40 percent for a low average income; the ordinance holds no table for that,
// and the income is not known here. It is left out, the page says so.
var reductions = [MaxEarly + 1]int{
	0, 6, 11, 17, 23, 28, 34, 40, 45, 51, 57, 62,
	68, 74, 79, 85, 91, 96, 102, 108, 113, 119, 125, 130,
	136,
}

// supplements are the rates for deferring, in per mille of the pension, by full years deferred (1 to 5) and the
// quarter of the year begun (0-2, 3-5, 6-8, 9-11 months). AHVV Art. 55ter para. 1, in force since 1 January 2025,
// unchanged in the edition of 1 January 2027.
var supplements = [5][4]int{
	{52, 66, 80, 94},
	{108, 123, 139, 155},
	{171, 188, 205, 222},
	{240, 258, 277, 296},
	{315, 0, 0, 0},
}

// minimums are the minimum full pension a month by the year it holds from. AHVG Art. 34 para. 5: 1260 francs from
// 2025 (edition of 1 January 2026), 1280 francs from 2027 (edition of 1 January 2027, ordinance of 2 October 2026 on
// the adjustment to wages and prices). The maximum is twice the minimum (Art. 34 para. 3), a couple's ceiling 150
// percent of the maximum (Art. 35 para. 1).
var minimums = []struct {
	from    int
	minimum int64
}{
	{2027, 1280},
	{2025, 1260},
}

// payments is how many monthly pensions a year pays: the 13th is a twelfth of what was drawn in the calendar year,
// paid in December (AHVG Art. 34ter, in force since 1 January 2026).
const payments = 13

// The variants of drawing, as the profile stores the choice.
const (
	Early     = "early"
	Reference = "reference"
	Late      = "late"
)

// Why nothing but the reference age is worked out for someone.
const (
	// Transition: a woman of the transitional generation.
	Transition = "transition"
	// Former: a woman born before it, with the reference age of the former law.
	Former = "former"
)

// maxAge ends the search for the point one variant catches up with another: a guard for the loop, not a figure of
// law or statistics.
const maxAge = 150 * 12

// Person is what one person entered. It is stored with the profile.
type Person struct {
	// Pension is the monthly pension at the reference age as the forecast names it.
	Pension int64 `json:"pension"`
	// Early and Late are the months before and after the reference age the earlier and the later variant start.
	Early int `json:"early"`
	Late  int `json:"late"`
	// Choice is the variant the household's sum is worked out with; empty means the reference age.
	Choice string `json:"choice,omitempty"`
}

// Inputs is what the household entered.
type Inputs struct {
	Me      *Person `json:"me,omitempty"`
	Partner *Person `json:"partner,omitempty"`
}

// Subject is a person as the calculation needs it: what the entry conversation knows, and what was entered.
type Subject struct {
	Birth  time.Time
	Female bool
	Person
}

// Age is an age in full years and months.
type Age struct {
	Years  int `json:"years"`
	Months int `json:"months"`
}

// Variant is one time to start drawing, for the person alone: a couple's ceiling is in Household.
type Variant struct {
	Kind string `json:"kind"`
	// Age is the age reached before the first pension is paid, From the month it is paid for (YYYY-MM).
	Age  Age    `json:"age"`
	From string `json:"from"`
	// Rate is the reduction or supplement in per mille of the pension, 0 at the reference age.
	Rate    int   `json:"rate"`
	Monthly int64 `json:"monthly"`
	// Yearly counts the 13th pension.
	Yearly int64 `json:"yearly"`
	// Even is the age from which drawing later has paid more in total: for the early variant against the reference
	// age, for the late one the late one against the reference age. Sums of the monthly pensions, without interest
	// or adjustments; nil when that point is never reached.
	Even *Age `json:"even,omitempty"`
}

// PersonResult is one person's reference age and, once a pension is entered, the variants.
type PersonResult struct {
	Reference Age    `json:"reference"`
	From      string `json:"from"`
	// Flexible says whether drawing earlier and later is worked out; Reason names why not.
	Flexible bool      `json:"flexible"`
	Reason   string    `json:"reason,omitempty"`
	Variants []Variant `json:"variants,omitempty"`
}

// Phase is what the household draws from one month on, until the next phase.
type Phase struct {
	From    string `json:"from"`
	Me      int64  `json:"me"`
	Partner int64  `json:"partner"`
	Sum     int64  `json:"sum"`
}

// Household is the pensions of everyone together, each drawn as chosen.
type Household struct {
	// Ceiling is the most a couple's two pensions may come to; 0 when none applies. Capped says it cut them.
	Ceiling int64 `json:"ceiling"`
	Capped  bool  `json:"capped"`
	// Phases follow the pensions from the first one drawn until nothing changes any more.
	Phases []Phase `json:"phases"`
	// Monthly is the last phase's sum, Yearly counts the 13th pension.
	Monthly int64 `json:"monthly"`
	Yearly  int64 `json:"yearly"`
}

// Result is the whole answer. A person whose date of birth or sex is not known has none; Household is there once
// everyone in it has a pension entered.
type Result struct {
	// Year is the year the amounts of the law are taken from, Maximum the highest full pension a month then.
	Year      int           `json:"year"`
	Maximum   int64         `json:"maximum"`
	Me        *PersonResult `json:"me,omitempty"`
	Partner   *PersonResult `json:"partner,omitempty"`
	Household *Household    `json:"household,omitempty"`
}

// Compare works out the variants of each person and the household's sum. partner is nil for someone planning alone;
// joint says the two are married or registered partners, who share a ceiling (AHVG Art. 35; ATSG Art. 13a puts the
// registered partnership on a par with marriage). year picks the amounts of the law.
func Compare(me, partner *Subject, joint bool, year int) Result {
	year, minimum := amounts(year)
	res := Result{Year: year, Maximum: 2 * minimum}
	res.Me = me.result()
	res.Partner = partner.result()

	var ds []draw
	for _, s := range []*Subject{me, partner} {
		if s == nil {
			continue
		}
		if !s.known() || s.Pension <= 0 {
			return res
		}
		ds = append(ds, s.draw())
	}
	if len(ds) == 0 {
		return res
	}
	var ceiling int64
	if joint && len(ds) == 2 {
		ceiling = 3 * minimum
	}
	res.Household = household(ds, ceiling)
	return res
}

func amounts(year int) (int, int64) {
	for _, m := range minimums {
		if year >= m.from {
			// No later year than the newest edition read: beyond it the amount may have moved on.
			return min(year, minimums[0].from), m.minimum
		}
	}
	last := minimums[len(minimums)-1]
	return last.from, last.minimum
}

func (s *Subject) known() bool {
	return s != nil && !s.Birth.IsZero()
}

// reference answers the reference age in months and why the flexible draw is not worked out, if so.
func (s *Subject) reference() (int, string) {
	if !s.Female {
		return referenceAge, ""
	}
	switch y := s.Birth.Year(); {
	case y < transitionFrom:
		return formerAge, Former
	case y <= 1963:
		return formerAge + 3*(y-transitionFrom+1), Transition
	case y <= transitionTo:
		return referenceAge, Transition
	default:
		return referenceAge, ""
	}
}

// first is the month the pension at the reference age is first paid for, counted in months since year 0: the
// entitlement begins on the first day of the month after the reference age is reached (AHVG Art. 21 para. 2), so
// the day of birth does not matter.
func (s *Subject) first(age int) int {
	return s.Birth.Year()*12 + int(s.Birth.Month()) - 1 + age + 1
}

// offset is the months the chosen variant starts before (negative) or after the reference age.
func (s *Subject) offset(kind string) int {
	switch kind {
	case Early:
		return -min(max(s.Early, 1), MaxEarly)
	case Late:
		return min(max(s.Late, MinLate), MaxLate)
	}
	return 0
}

// rate is the reduction (negative) or supplement in per mille for a start offset months from the reference age.
func rate(offset int) int {
	switch {
	case offset < 0:
		return -reductions[-offset]
	case offset > 0:
		return supplements[offset/12-1][offset%12/3]
	}
	return 0
}

func (s *Subject) result() *PersonResult {
	if !s.known() {
		return nil
	}
	age, reason := s.reference()
	first := s.first(age)
	res := &PersonResult{Reference: years(age), From: month(first), Flexible: reason == "", Reason: reason}
	if s.Pension <= 0 {
		return res
	}
	kinds := []string{Reference}
	if res.Flexible {
		kinds = []string{Early, Reference, Late}
	}
	for _, kind := range kinds {
		off := s.offset(kind)
		r := rate(off)
		monthly := s.Pension + adjust(r, s.Pension, 1)
		v := Variant{
			Kind:    kind,
			Age:     years(age + off),
			From:    month(first + off),
			Rate:    r,
			Monthly: monthly,
			Yearly:  payments * monthly,
		}
		// Whoever starts later draws more a month but for fewer months.
		switch {
		case off < 0:
			v.Even = even(age, off, monthly, 0, s.Pension)
		case off > 0:
			v.Even = even(age, 0, s.Pension, off, monthly)
		}
		res.Variants = append(res.Variants, v)
	}
	return res
}

// even finds the age from which a pension of later francs started at month b (counted from the reference age) has
// paid more in total than one of sooner francs started at month a < b.
func even(age, a int, sooner int64, b int, later int64) *Age {
	if later <= sooner {
		return nil
	}
	// After t months of the later pension: later*t > sooner*(t+b-a).
	t := sooner*int64(b-a)/(later-sooner) + 1
	if at := int64(age+b) + t; at < maxAge {
		res := years(int(at))
		return &res
	}
	return nil
}

// adjust is the reduction or supplement in francs: the rate on the average of the sum pensions drawn early or
// deferred over n months (AHVV Art. 56bis para. 3 and Art. 55ter para. 2), rounded to the franc like a monthly
// pension (AHVV Art. 53 para. 2).
func adjust(rate int, sum int64, n int) int64 {
	if rate < 0 {
		return -divRound(int64(-rate)*sum, int64(n)*1000)
	}
	return divRound(int64(rate)*sum, int64(n)*1000)
}

// draw is one person's chosen way of drawing: the pension, the month it would start at the reference age and the
// month it does.
type draw struct {
	pension    int64
	ref, start int
	// capped is the pension once the ceiling cut it; household sets it.
	capped int64
}

func (s *Subject) draw() draw {
	t, _ := s.Timing()
	return draw{pension: s.Pension, ref: t.Reference, start: t.Start}
}

// Timing is when a person's pension starts. Months are counted the way Month names them.
type Timing struct {
	// Age is the reference age in months, Reference the first month the pension is paid for at that age.
	Age       int
	Reference int
	// Kind is the variant the household's sum is worked out with, Start the first month it pays. Without the
	// flexible draw worked out (Flexible false) that is the reference age, whatever was chosen.
	Kind     string
	Start    int
	Flexible bool
}

// Timing answers when the pension starts; false for someone whose date of birth or sex is not known.
func (s *Subject) Timing() (Timing, bool) {
	if !s.known() {
		return Timing{}, false
	}
	age, reason := s.reference()
	t := Timing{Age: age, Reference: s.first(age), Kind: Reference, Flexible: reason == ""}
	t.Start = t.Reference
	if t.Flexible && (s.Choice == Early || s.Choice == Late) {
		t.Kind = s.Choice
		t.Start += s.offset(s.Choice)
	}
	return t, true
}

// Month names a month counted since year 0 as YYYY-MM.
func Month(m int) string {
	return month(m)
}

// entitled is the first month the person counts for the ceiling: from the reference age on, drawn or deferred, and
// earlier when drawn early (AHVG Art. 35 para. 1 let. a; leaflet 3.04 no. 13 and example 26: a deferred pension is
// capped once the spouse reaches the reference age, and so is the spouse's).
func (d draw) entitled() int {
	return min(d.ref, d.start)
}

// household follows the pensions month by month, the way the leaflet's examples do (3.04 no. 24 to 26):
//
//   - From the month both are entitled, the two pensions are cut in proportion to fit the ceiling (AHVG Art. 35
//     para. 3; leaflet 3.01, example to no. 23).
//   - Drawn early, the pension of the month is reduced by the rate until the reference age. From then on the
//     reduction is a fixed amount: the rate on the average of the unreduced pensions drawn early (AHVV Art. 56bis
//     para. 3).
//   - Deferred, the pension of the month gets a fixed supplement: the rate on the average of the pensions deferred
//     (AHVV Art. 55ter para. 2).
//
// The pension itself stays the forecast's throughout. In fact the one drawn early is a partial pension until the
// reference age, for the contribution years still missing (AHVG Art. 40 para. 4), by a scale the Federal Social
// Insurance Office sets (AHVV Art. 52 para. 1bis); and a ceiling for incomplete contribution periods is lower (AHVV
// Art. 53bis). Neither is known from the forecast, the page says so.
func household(ds []draw, ceiling int64) *Household {
	res := &Household{Ceiling: ceiling}
	var sum int64
	both, from, to := 0, ds[0].start, 0
	for _, d := range ds {
		sum += d.pension
		both = max(both, d.entitled())
		from = min(from, d.start)
		to = max(to, d.start, d.ref)
	}
	res.Capped = ceiling > 0 && sum > ceiling
	// The first pension is rounded to the franc (AHVV Art. 53 para. 2) and the second gets the rest: rounded each on
	// its own, two halves would both go up and the sum end a franc above the ceiling the page names.
	if res.Capped {
		ds[0].capped = divRound(ds[0].pension*ceiling, sum)
		ds[1].capped = ceiling - ds[0].capped
	}
	base := func(d draw, m int) int64 {
		if res.Capped && m >= both {
			return d.capped
		}
		return d.pension
	}
	paid := func(d draw, m int) int64 {
		if m < d.start {
			return 0
		}
		lo, hi := min(d.start, d.ref), max(d.start, d.ref)
		if lo == hi {
			return base(d, m)
		}
		r := rate(d.start - d.ref)
		if m < d.ref {
			return base(d, m) + adjust(r, base(d, m), 1)
		}
		var drawn int64
		for i := lo; i < hi; i++ {
			drawn += base(d, i)
		}
		return base(d, m) + adjust(r, drawn, hi-lo)
	}
	var last Phase
	for m := from; m <= to; m++ {
		p := Phase{From: month(m), Me: paid(ds[0], m)}
		if len(ds) == 2 {
			p.Partner = paid(ds[1], m)
		}
		p.Sum = p.Me + p.Partner
		if m == from || p.Me != last.Me || p.Partner != last.Partner {
			res.Phases = append(res.Phases, p)
			last = p
		}
	}
	res.Monthly = last.Sum
	res.Yearly = payments * res.Monthly
	return res
}

func years(months int) Age {
	return Age{Years: months / 12, Months: months % 12}
}

func month(m int) string {
	return fmt.Sprintf("%04d-%02d", m/12, m%12+1)
}

// divRound divides two non-negative numbers, rounding half up.
func divRound(a, b int64) int64 {
	return (a + b/2) / b
}
