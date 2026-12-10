package ahv

import (
	"reflect"
	"testing"
	"time"
)

func born(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func subject(birth time.Time, female bool, pension int64, choice string) *Subject {
	return &Subject{
		Birth:  birth,
		Female: female,
		Person: Person{Pension: pension, Early: MaxEarly, Late: MaxLate, Choice: choice},
	}
}

func TestReferenceAge(t *testing.T) {
	cases := []struct {
		name   string
		birth  time.Time
		female bool
		age    Age
		from   string
		reason string
	}{
		{"man", born(1966, time.March, 15), false, Age{65, 0}, "2031-04", ""},
		// Reached on the first of a month, paid from the next.
		{"first of the month", born(1966, time.March, 1), false, Age{65, 0}, "2031-04", ""},
		{"december", born(1966, time.December, 31), false, Age{65, 0}, "2032-01", ""},
		{"leap day", born(1968, time.February, 29), false, Age{65, 0}, "2033-03", ""},
		{"woman 1960", born(1960, time.June, 10), true, Age{64, 0}, "2024-07", Former},
		{"woman 1961", born(1961, time.June, 10), true, Age{64, 3}, "2025-10", Transition},
		{"woman 1962", born(1962, time.June, 10), true, Age{64, 6}, "2027-01", Transition},
		{"woman 1963", born(1963, time.June, 10), true, Age{64, 9}, "2028-04", Transition},
		{"woman 1964", born(1964, time.June, 10), true, Age{65, 0}, "2029-07", Transition},
		{"woman 1969", born(1969, time.June, 10), true, Age{65, 0}, "2034-07", Transition},
		{"woman 1970", born(1970, time.June, 10), true, Age{65, 0}, "2035-07", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			res := Compare(subject(c.birth, c.female, 0, ""), nil, false, 2026)
			got := res.Me
			if got.Reference != c.age || got.From != c.from || got.Reason != c.reason || got.Flexible != (c.reason == "") {
				t.Errorf("got %+v, want age %v from %s reason %q", *got, c.age, c.from, c.reason)
			}
			if got.Variants != nil || res.Household != nil {
				t.Errorf("no pension entered, yet variants %v, household %v", got.Variants, res.Household)
			}
		})
	}
}

func TestRates(t *testing.T) {
	// Spot checks against the tables of AHVV Art. 56bis and 55ter.
	cases := map[int]int{
		-1: -6, -11: -62, -12: -68, -15: -85, -23: -130, -24: -136,
		0:  0,
		12: 52, 14: 52, 15: 66, 23: 94, 24: 108, 36: 171, 42: 205, 48: 240, 59: 296, 60: 315,
	}
	for offset, want := range cases {
		if got := rate(offset); got != want {
			t.Errorf("rate(%d) = %d, want %d", offset, got, want)
		}
	}
	// Each further month costs or brings at least as much.
	var offsets []int
	for off := -MaxEarly; off <= 0; off++ {
		offsets = append(offsets, off)
	}
	for off := MinLate; off <= MaxLate; off++ {
		offsets = append(offsets, off)
	}
	for i, off := range offsets[1:] {
		if before := offsets[i]; rate(off) < rate(before) {
			t.Errorf("rate falls from %d months (%d) to %d (%d)", before, rate(before), off, rate(off))
		}
	}
}

func TestAdjust(t *testing.T) {
	// Leaflet 3.04 (1 January 2026), no. 24: 60 % of 2463 francs drawn 15 months early.
	if got := adjust(-85, 1478, 1); got != -126 {
		t.Errorf("reduction of the month = %d, want -126", got)
	}
	if got := adjust(-85, 1397, 1); got != -119 {
		t.Errorf("reduction of the capped month = %d, want -119", got)
	}
	// No. 25: the definitive reduction, 10 months at 1478 and 5 at 1397 francs.
	if got := adjust(-85, 1478*10+1397*5, 15); got != -123 {
		t.Errorf("definitive reduction = %d, want -123", got)
	}
	// No. 26: three years deferred, 22 months at 2450, 2 at 2520 and 12 at 1890 francs.
	if got := adjust(171, 2450*22+2520*2+1890*12, 36); got != 388 {
		t.Errorf("supplement = %d, want 388", got)
	}
}

func TestVariants(t *testing.T) {
	// A man born in March 1966 with a forecast of 2000 francs: reference age reached in March 2031.
	res := Compare(subject(born(1966, time.March, 15), false, 2000, ""), nil, false, 2026)
	want := []Variant{
		// 13.6 % of 2000 = 272. The reference age catches up after 1728*24/272 = 152.47, so in the 153rd month.
		{Kind: Early, Age: Age{63, 0}, From: "2029-04", Rate: -136, Monthly: 1728, Yearly: 22464, Even: &Age{77, 9}},
		{Kind: Reference, Age: Age{65, 0}, From: "2031-04", Monthly: 2000, Yearly: 26000},
		// 31.5 % of 2000 = 630. Ahead after 2000*60/630 = 190.48, so in the 191st month after age 70.
		{Kind: Late, Age: Age{70, 0}, From: "2036-04", Rate: 315, Monthly: 2630, Yearly: 34190, Even: &Age{85, 11}},
	}
	if !reflect.DeepEqual(res.Me.Variants, want) {
		t.Errorf("variants\n got %+v\nwant %+v", res.Me.Variants, want)
	}
	if res.Year != 2026 || res.Maximum != 2520 {
		t.Errorf("year %d maximum %d, want 2026 and 2520", res.Year, res.Maximum)
	}
	wantHouse := &Household{Phases: []Phase{{From: "2031-04", Me: 2000, Sum: 2000}}, Monthly: 2000, Yearly: 26000}
	if !reflect.DeepEqual(res.Household, wantHouse) {
		t.Errorf("household\n got %+v\nwant %+v", res.Household, wantHouse)
	}
}

func TestVariantsOwnMonths(t *testing.T) {
	s := subject(born(1966, time.March, 15), false, 2000, "")
	s.Early, s.Late = 7, 27
	v := Compare(s, nil, false, 2026).Me.Variants
	// 4.0 % and, for 2 years and 3 months, 12.3 %.
	if v[0].Age != (Age{64, 5}) || v[0].From != "2030-09" || v[0].Monthly != 1920 {
		t.Errorf("early: %+v", v[0])
	}
	if v[2].Age != (Age{67, 3}) || v[2].From != "2033-07" || v[2].Monthly != 2246 {
		t.Errorf("late: %+v", v[2])
	}
}

func TestEvenNeverReached(t *testing.T) {
	// 0.6 % of 50 francs rounds to nothing: the pension drawn a month early is never caught up with.
	s := subject(born(1966, time.March, 15), false, 50, "")
	s.Early = 1
	if v := Compare(s, nil, false, 2026).Me.Variants[0]; v.Monthly != 50 || v.Even != nil {
		t.Errorf("got %+v, want 50 francs and no point", v)
	}
}

func TestTransitionOnlyReferenceAge(t *testing.T) {
	res := Compare(subject(born(1965, time.May, 2), true, 1800, Early), nil, false, 2026)
	want := []Variant{{Kind: Reference, Age: Age{65, 0}, From: "2030-06", Monthly: 1800, Yearly: 23400}}
	if !reflect.DeepEqual(res.Me.Variants, want) {
		t.Errorf("variants: %+v", res.Me.Variants)
	}
	// The stored choice of an earlier draw does not count either.
	if p := res.Household.Phases; len(p) != 1 || p[0] != (Phase{From: "2030-06", Me: 1800, Sum: 1800}) {
		t.Errorf("phases: %+v", p)
	}
}

func TestCeiling(t *testing.T) {
	// Leaflet 3.01 (1 January 2026), example to no. 23: 1935 and 1915 francs become 1900 and 1880.
	man := subject(born(1961, time.September, 5), false, 1935, "")
	woman := subject(born(1970, time.January, 5), true, 1915, "")
	res := Compare(man, woman, true, 2026)
	want := &Household{
		Ceiling: 3780,
		Capped:  true,
		Phases: []Phase{
			{From: "2026-10", Me: 1935, Sum: 1935},
			{From: "2035-02", Me: 1900, Partner: 1880, Sum: 3780},
		},
		Monthly: 3780,
		Yearly:  49140,
	}
	if !reflect.DeepEqual(res.Household, want) {
		t.Errorf("household\n got %+v\nwant %+v", res.Household, want)
	}

	// From 2027 the minimum pension is 1280 francs, the ceiling 3840: 1935 * 3840 / 3850 = 1929.97 and
	// 1915 * 3840 / 3850 = 1910.03.
	res = Compare(man, woman, true, 2027)
	last := Phase{From: "2035-02", Me: 1930, Partner: 1910, Sum: 3840}
	if h := res.Household; h.Ceiling != 3840 || !h.Capped || h.Phases[len(h.Phases)-1] != last {
		t.Errorf("2027: %+v", h)
	}
	if res.Maximum != 2560 {
		t.Errorf("maximum 2027 = %d, want 2560", res.Maximum)
	}

	// Not married: no ceiling.
	res = Compare(man, woman, false, 2026)
	if h := res.Household; h.Ceiling != 0 || h.Capped || h.Monthly != 3850 {
		t.Errorf("unmarried: %+v", h)
	}
}

func TestCeilingWithEarlyAndLate(t *testing.T) {
	// Two maximum pensions of 2520 francs, ceiling 3780: 1890 each once both are entitled.
	//
	// He, born March 1964, reference age April 2029, draws 15 months early, from January 2028.
	// She, born May 1963 (taken as a man's dates to keep her flexible), reference age June 2028, defers 36 months
	// to June 2031.
	he := subject(born(1964, time.March, 10), false, 2520, Early)
	he.Early = 15
	she := subject(born(1963, time.May, 10), false, 2520, Late)
	she.Late = 36
	res := Compare(he, she, true, 2026)

	// He, January to May 2028, alone: 2520 less 8.5 % (214.2) = 2306.
	// From June 2028 she is entitled though she defers: 1890 less 8.5 % (160.65, 161) = 1729.
	// April 2029, his reference age: reduction (5*2520 + 10*1890) * 8.5 % / 15 = 178.5, 179; 1890 - 179 = 1711.
	// June 2031, she calls: all 36 months were capped, 1890 * 17.1 % = 323.19; 1890 + 323 = 2213.
	want := []Phase{
		{From: "2028-01", Me: 2306, Sum: 2306},
		{From: "2028-06", Me: 1729, Sum: 1729},
		{From: "2029-04", Me: 1711, Sum: 1711},
		{From: "2031-06", Me: 1711, Partner: 2213, Sum: 3924},
	}
	if !reflect.DeepEqual(res.Household.Phases, want) {
		t.Errorf("phases\n got %+v\nwant %+v", res.Household.Phases, want)
	}
	if h := res.Household; h.Monthly != 3924 || h.Yearly != 13*3924 || !h.Capped {
		t.Errorf("sum: %+v", h)
	}
}

func TestDeferredBeforeTheSpouseIsEntitled(t *testing.T) {
	// Leaflet 3.04 no. 26, with today's amounts throughout: she defers three years, he reaches the reference age
	// after two of them. 24 months at 2520 and 12 at 1890 francs: (60480 + 22680) * 17.1 % / 36 = 395.01.
	she := subject(born(1958, time.February, 20), false, 2520, Late)
	she.Late = 36
	he := subject(born(1960, time.February, 20), false, 2520, "")
	res := Compare(she, he, true, 2026)
	want := []Phase{
		{From: "2025-03", Partner: 1890, Sum: 1890},
		{From: "2026-03", Me: 2285, Partner: 1890, Sum: 4175},
	}
	if !reflect.DeepEqual(res.Household.Phases, want) {
		t.Errorf("phases\n got %+v\nwant %+v", res.Household.Phases, want)
	}
}

func TestHouseholdNeedsEveryone(t *testing.T) {
	me := subject(born(1966, time.March, 15), false, 2000, "")
	cases := map[string]*Subject{
		"no pension yet": subject(born(1967, time.March, 15), true, 0, ""),
		"no birth date":  {Person: Person{Pension: 1500}},
	}
	for name, partner := range cases {
		res := Compare(me, partner, true, 2026)
		if res.Household != nil {
			t.Errorf("%s: household %+v", name, res.Household)
		}
		if res.Me == nil || len(res.Me.Variants) != 3 {
			t.Errorf("%s: own variants missing", name)
		}
	}
	if res := Compare(nil, nil, false, 2026); res.Me != nil || res.Household != nil {
		t.Errorf("nobody: %+v", res)
	}
}

func TestCeilingIsNeverExceededByRounding(t *testing.T) {
	// 1900 * 3780 / 4000 = 1795.5 and 2100 * 3780 / 4000 = 1984.5: both rounded up would make 3781.
	a := subject(born(1960, time.March, 15), false, 1900, "")
	b := subject(born(1960, time.March, 15), false, 2100, "")
	h := Compare(a, b, true, 2026).Household
	want := []Phase{{From: "2025-04", Me: 1796, Partner: 1984, Sum: 3780}}
	if !reflect.DeepEqual(h.Phases, want) {
		t.Errorf("phases %+v, want %+v", h.Phases, want)
	}
	// Two people with the same dates and pension are still two.
	twin := Compare(subject(born(1960, time.March, 15), false, 2001, ""),
		subject(born(1960, time.March, 15), false, 2001, ""), true, 2026).Household
	if p := twin.Phases[0]; p.Me != 1890 || p.Partner != 1890 {
		t.Errorf("twins: %+v", p)
	}
}

func TestAmountsAfterTheNewestEditionRead(t *testing.T) {
	if res := Compare(nil, nil, false, 2031); res.Year != 2027 || res.Maximum != 2560 {
		t.Errorf("got year %d maximum %d, want the amounts named as of 2027", res.Year, res.Maximum)
	}
}

func TestAmountsBeforeTheFirstKnownYear(t *testing.T) {
	if res := Compare(nil, nil, false, 2020); res.Year != 2025 || res.Maximum != 2520 {
		t.Errorf("got year %d maximum %d", res.Year, res.Maximum)
	}
}
