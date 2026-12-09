package pension

import (
	"reflect"
	"testing"
)

// Invented figures: savings of 500 000 francs, a pension of 30 000 a year, projected for age 65.
var jan = Person{Age: 65, Capital: 500_000, Pension: 30_000}

func TestCompareOnePerson(t *testing.T) {
	got := Compare(Inputs{Me: &jan, Share: 50})
	want := &PersonResult{
		// 30 000 / 500 000 = 6.00 %.
		Rate: 600,
		Variants: []Variant{
			{Share: 0, Pension: 30_000},
			// Half of each. 250 000 pays 15 000 for 16 years (240 000), at ages 65 to 80; at 81 only 10 000 is
			// left.
			{Share: 50, Pension: 15_000, Capital: 250_000, Lasts: 81},
			// 500 000 pays 30 000 for 16 years (480 000); at 81 only 20 000 is left.
			{Share: 100, Pension: 0, Capital: 500_000, Lasts: 81},
		},
	}
	if !reflect.DeepEqual(got.Me, want) {
		t.Errorf("me = %+v, want %+v", got.Me, want)
	}
	if got.Partner != nil || got.Household != nil {
		t.Errorf("partner = %v, household = %v, want none for one person", got.Partner, got.Household)
	}
}

func TestCompareRounds(t *testing.T) {
	// 33 % of 30 001 is 9 900.33, given up as 9 900: 20 101 stays a pension. 33 % of 500 001 is 165 000.33.
	// 165 000 pays 9 900 for 16 years (158 400), at 81 only 6 600 is left.
	// Rate: 30 001 / 500 001 = 6.00018 %, in basis points 600.
	p := Person{Age: 65, Capital: 500_001, Pension: 30_001}
	got := Compare(Inputs{Me: &p, Share: 33}).Me
	want := Variant{Share: 33, Pension: 20_101, Capital: 165_000, Lasts: 81}
	if got.Variants[1] != want || got.Rate != 600 {
		t.Errorf("mix = %+v rate = %d, want %+v and 600", got.Variants[1], got.Rate, want)
	}
}

func TestLasts(t *testing.T) {
	for name, tc := range map[string]struct {
		age             int
		capital, amount int64
		ret             int
		want            int
		forever         bool
	}{
		"no capital":         {65, 0, 1_000, 0, 0, false},
		"nothing taken":      {65, 1_000, 0, 0, 0, false},
		"less than one year": {65, 900, 1_000, 0, 65, false},
		// 3 000 pays 1 000 at 65, 66 and 67; nothing is left at 68.
		"exactly used up": {65, 3_000, 1_000, 0, 68, false},
		// At 10 %: 3 000 - 1 000 = 2 000, grows to 2 200; - 1 000 = 1 200, grows to 1 320; - 1 000 = 320, grows
		// to 352; at 68 that no longer covers 1 000. The return did not buy a fourth year.
		"return, same years": {65, 3_000, 1_000, 1_000, 68, false},
		// At 10 %: 3 700 - 1 000 = 2 700, grows to 2 970; then 1 970 to 2 167; then 1 167 to 1 283.70; at 68 that
		// covers a fourth year and leaves 283.70, growing to 312.07; at 69 short. At 0 % it ends at 68.
		"return buys a year": {65, 3_700, 1_000, 1_000, 69, false},
		// 11 000 - 1 000 = 10 000, grows by 1 000 back to 11 000: it never shrinks.
		"return covers it": {65, 11_000, 1_000, 1_000, 0, true},
		// 1 000 000 pays 1 a year: 85 years on, at 150, it is still there.
		"outlasts the run": {65, 1_000_000, 1, 0, 0, true},
	} {
		got, forever := lasts(tc.age, tc.capital, tc.amount, tc.ret)
		if got != tc.want || forever != tc.forever {
			t.Errorf("%s: lasts = %d, %v, want %d, %v", name, got, forever, tc.want, tc.forever)
		}
	}
}

func TestCompareCouple(t *testing.T) {
	maria := Person{Age: 64, Capital: 200_000, Pension: 11_000}
	got := Compare(Inputs{Me: &jan, Partner: &maria, Share: 25, Return: 100})
	// Maria: 11 000 / 200 000 = 5.50 %.
	if got.Partner == nil || got.Partner.Rate != 550 {
		t.Fatalf("partner = %+v, want a rate of 550", got.Partner)
	}
	want := []Total{
		{Share: 0, Pension: 41_000},
		// Jan 22 500 + 125 000, Maria 8 250 + 50 000.
		{Share: 25, Pension: 30_750, Capital: 175_000},
		{Share: 100, Capital: 700_000},
	}
	if !reflect.DeepEqual(got.Household, want) {
		t.Errorf("household = %+v, want %+v", got.Household, want)
	}
}

func TestCompareIncomplete(t *testing.T) {
	half := Person{Age: 65, Capital: 500_000}
	got := Compare(Inputs{Me: &half, Partner: &jan, Share: 50})
	if got.Me != nil || got.Partner == nil || got.Household != nil {
		t.Errorf("got %+v, want only the partner compared", got)
	}
	if got := Compare(Inputs{}); got.Me != nil || got.Partner != nil {
		t.Errorf("got %+v from nothing, want nothing", got)
	}
}
