package deadlines

import (
	"reflect"
	"testing"
	"time"

	"github.com/trick77/fyrabig/backend/internal/ahv"
)

func day(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// man is born on 15 March 1966: 65 in March 2031, the pension from April 2031.
func man(choice string, early, late int) *Subject {
	return &Subject{
		Subject: ahv.Subject{
			Birth:  day(1966, time.March, 15),
			Person: ahv.Person{Pension: 2000, Early: early, Late: late, Choice: choice},
		},
		Forecast: true,
	}
}

// months flattens the dates to "code month" or "code month..until", in order.
func months(p *Person) []string {
	var res []string
	for _, e := range p.Dates {
		s := e.Code + " " + e.Month
		if e.Until != "" {
			s += ".." + e.Until
		}
		res = append(res, s)
	}
	return res
}

func check(t *testing.T, p *Person, want []string) {
	t.Helper()
	if got := months(p); !reflect.DeepEqual(got, want) {
		t.Errorf("dates:\n got %q\nwant %q", got, want)
	}
}

var before = day(2026, time.December, 10)

func TestAtTheReferenceAge(t *testing.T) {
	p := List(man("", 24, 60), false, before)
	if p.Draw != ahv.Reference || !p.Flexible || len(p.Open) != 0 {
		t.Errorf("got draw %q flexible %v open %v", p.Draw, p.Flexible, p.Open)
	}
	check(t, p, []string{
		"ahv_earliest 2029-04",
		// Three to four months before March 2031, the month he turns 65.
		"ahv_register 2030-11..2030-12",
		"ahv_contributions 2031-03",
		"ahv_reference 2031-04",
		"ahv_defer 2032-03",
	})
}

func TestDrawnEarly(t *testing.T) {
	// 15 months early: from January 2030.
	p := List(man(ahv.Early, 15, 60), false, before)
	if p.Draw != ahv.Early {
		t.Errorf("draw %q", p.Draw)
	}
	check(t, p, []string{
		"ahv_earliest 2029-04",
		"ahv_register 2029-09..2029-10",
		"ahv_apply 2029-12",
		"ahv_start 2030-01",
		"ahv_contributions 2031-03",
		"ahv_reference 2031-04",
	})
}

func TestDeferred(t *testing.T) {
	// 18 months: from October 2032.
	p := List(man(ahv.Late, 24, 18), false, before)
	check(t, p, []string{
		"ahv_earliest 2029-04",
		"ahv_contributions 2031-03",
		"ahv_reference 2031-04",
		"ahv_defer 2032-03",
		"ahv_call 2032-09",
		"ahv_start 2032-10",
		"ahv_latest 2036-04",
	})
}

func TestDeferredToTheEnd(t *testing.T) {
	p := List(man(ahv.Late, 24, 60), false, before)
	check(t, p, []string{
		"ahv_earliest 2029-04",
		"ahv_contributions 2031-03",
		"ahv_reference 2031-04",
		"ahv_defer 2032-03",
		"ahv_call 2036-03",
		"ahv_start 2036-04",
	})
}

func TestBornOnTheFirst(t *testing.T) {
	// 65 on 1 May 2031, the pension from June: a year after the reference age is 1 May 2032.
	s := man(ahv.Late, 24, 12)
	s.Birth = day(1966, time.May, 1)
	check(t, List(s, false, before), []string{
		"ahv_earliest 2029-06",
		"ahv_contributions 2031-05",
		"ahv_reference 2031-06",
		"ahv_defer 2032-05",
		"ahv_call 2032-05",
		"ahv_start 2032-06",
		"ahv_latest 2036-06",
	})
}

func TestTransitionalGeneration(t *testing.T) {
	// Born June 1963: 64 and nine months in March 2028, the pension from April. Her choice to draw early does not
	// count, nothing but the reference age is worked out.
	s := &Subject{
		Subject: ahv.Subject{
			Birth:  day(1963, time.June, 10),
			Female: true,
			Person: ahv.Person{Pension: 2000, Early: 12, Late: 12, Choice: ahv.Early},
		},
		Pillar3a: true,
	}
	p := List(s, false, before)
	if p.Draw != ahv.Reference || p.Flexible {
		t.Errorf("got draw %q flexible %v", p.Draw, p.Flexible)
	}
	if !reflect.DeepEqual(p.Open, []string{AHVForecast}) {
		t.Errorf("open %v", p.Open)
	}
	check(t, p, []string{
		"3a_earliest 2023-03",
		"ahv_register 2027-11..2027-12",
		"ahv_contributions 2028-03",
		"3a_due 2028-03",
		"ahv_reference 2028-04",
		"3a_latest 2033-03",
	})
}

func TestFundAndVestedBenefits(t *testing.T) {
	s := man("", 24, 60)
	s.Fund, s.Vested = true, true
	single := List(s, false, before)
	if !reflect.DeepEqual(single.Open, []string{FundCapital}) {
		t.Errorf("alone: open %v", single.Open)
	}
	p := List(s, true, before)
	if !reflect.DeepEqual(p.Open, []string{FundCapital, FundConsent, VestedConsent}) {
		t.Errorf("married: open %v", p.Open)
	}
	check(t, p, []string{
		"fund_earliest 2024-03",
		"fz_earliest 2026-03",
		"ahv_earliest 2029-04",
		"ahv_register 2030-11..2030-12",
		"ahv_contributions 2031-03",
		"fz_due 2031-03",
		"ahv_reference 2031-04",
		"ahv_defer 2032-03",
		"fund_latest 2036-03",
		"fz_latest 2036-03",
	})
}

func TestPast(t *testing.T) {
	past := func(now time.Time) map[string]string {
		res := map[string]string{}
		s := man(ahv.Early, 15, 60)
		s.Pillar3a = true
		for _, e := range List(s, false, now).Dates {
			res[e.Code] = e.State
		}
		return res
	}
	// The running month is not over, a span only once its last month is. What opened stays open.
	got := past(day(2029, time.October, 31))
	if got[AHVEarliest] != Since || got[AHVRegister] != "" || got[AHVApply] != "" {
		t.Errorf("October 2029: %v", got)
	}
	got = past(day(2029, time.November, 1))
	if got[AHVRegister] != Over || got[AHVApply] != "" || got[AHVStart] != "" {
		t.Errorf("November 2029: %v", got)
	}
	// The pension runs from its first month on.
	got = past(day(2030, time.January, 1))
	if got[AHVApply] != Over || got[AHVStart] != Reached || got[AHVReference] != "" {
		t.Errorf("January 2030: %v", got)
	}
	// February 2031 is the last month to register an early draw, for March; then that is over too.
	got = past(day(2031, time.February, 28))
	if got[AHVEarliest] != Since || got[Pillar3aEarliest] != Since {
		t.Errorf("February 2031: %v", got)
	}
	got = past(day(2031, time.March, 1))
	if got[AHVEarliest] != Over || got[AHVContributions] != "" || got[Pillar3aDue] != Reached {
		t.Errorf("March 2031: %v", got)
	}
	got = past(day(2031, time.April, 1))
	if got[AHVContributions] != Over || got[AHVReference] != Reached || got[Pillar3aEarliest] != Since {
		t.Errorf("April 2031: %v", got)
	}
	// Five years on, the tied pension can no longer be deferred: what opened is over.
	got = past(day(2036, time.April, 1))
	if got[Pillar3aEarliest] != Over || got[Pillar3aLatest] != Over {
		t.Errorf("April 2036: %v", got)
	}
}

func TestUnknown(t *testing.T) {
	if List(nil, false, before) != nil || List(&Subject{}, false, before) != nil {
		t.Error("someone without a date of birth has a list")
	}
}
