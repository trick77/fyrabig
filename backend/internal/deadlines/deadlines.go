// Package deadlines lists what a person has to do by when on the way into retirement: the months that follow from
// the date of birth and the time chosen for the AHV pension, and what only the pension fund's rules can date.
//
// Every rule carries its source. The laws were read in the consolidated editions on fedlex.admin.ch: AHVG
// (SR 831.10) and AHVV (SR 831.101) of 1 January 2026, BVG (SR 831.40), BVV 2 (SR 831.441.1) and BVV 3
// (SR 831.461.3) of 1 January 2025, FZV (SR 831.425) of 1 January 2024; the AHV/IV leaflets 3.01, 3.04 and 3.06 of
// 1 January 2026.
//
// An entry is a code, the UI holds the wording. A month stands for the whole month: where the law names a day (the
// last one of a month, a birthday), the wording says so.
package deadlines

import (
	"slices"
	"time"

	"github.com/trick77/fyrabig/backend/internal/ahv"
)

// What follows from the AHV pension.
const (
	// AHVEarliest is the first month the pension can be drawn early: from the completed 63rd year, two years before
	// the reference age (AHVG Art. 40 para. 1).
	AHVEarliest = "ahv_earliest"
	// AHVRegister is when to hand in the registration: about three to four months before the reference age is
	// reached or, drawn early, before the start wanted (leaflet 3.01 no. 8, leaflet 3.04 no. 6).
	AHVRegister = "ahv_register"
	// AHVApply is the month by whose last day the registration for drawing early has to be in: the month before the
	// first pension. Later, the pension starts a month later; never backwards (leaflet 3.04 no. 6).
	AHVApply = "ahv_apply"
	// AHVStart is the first month of the pension as chosen, earlier or later than the reference age.
	AHVStart = "ahv_start"
	// AHVContributions is the month to whose end someone not working owes contributions, drawing the pension early
	// or not: the one the reference age is reached in (AHVG Art. 3; leaflet 3.04 no. 8).
	AHVContributions = "ahv_contributions"
	// AHVReference is the first month of the pension at the reference age: the month after it is reached (AHVG
	// Art. 21; transitional provisions of the amendment of 17 December 2021, letter a).
	AHVReference = "ahv_reference"
	// AHVDefer is the month by which deferring has to be declared: at the latest one year after the reference age is
	// reached. Later, the pension is paid without a supplement (AHVV Art. 55quater para. 1; leaflet 3.04 no. 19).
	AHVDefer = "ahv_defer"
	// AHVCall is the month by whose end the deferred pension has to be called: it is paid from the month after the
	// call at the earliest (leaflet 3.04 no. 21).
	AHVCall = "ahv_call"
	// AHVLatest is the first month after the longest deferral, five years (AHVG Art. 39 para. 1). The pension still
	// has to be called in writing (leaflet 3.04 no. 22).
	AHVLatest = "ahv_latest"
)

// What follows from the occupational and the tied pension. The reference age is the AHV's (BVG Art. 13 para. 1; for
// women born up to 1963 BVV 2 Art. 62d).
const (
	// FundEarliest is the month of the 58th birthday: no fund's rules may let someone retire earlier (BVV 2
	// Art. 1i para. 1). Whether they let someone retire before 63 is theirs to say (BVG Art. 13 para. 2 and 3).
	FundEarliest = "fund_earliest"
	// FundLatest is the month of the 70th birthday: the pension fund's benefit can be deferred until then, and only
	// while working (BVG Art. 13 para. 2, Art. 13b para. 2).
	FundLatest = "fund_latest"

	// Pillar3a: paid out five years before the reference age is reached at the earliest, due when it is reached,
	// deferred by five years at most by someone who proves to go on working (BVV 3 Art. 3 para. 1).
	Pillar3aEarliest = "3a_earliest"
	Pillar3aDue      = "3a_due"
	Pillar3aLatest   = "3a_latest"

	// Vested benefits (Freizügigkeit): the same three (FZV Art. 16 para. 1).
	VestedEarliest = "fz_earliest"
	VestedDue      = "fz_due"
	VestedLatest   = "fz_latest"
)

// What has no date here.
const (
	// AHVForecast: the forecast of the pension is not at hand yet; the compensation office works it out on request,
	// at any time (leaflet 3.06 no. 1).
	AHVForecast = "ahv_forecast"
	// FundCapital: the fund's rules may set a period of notice for taking capital instead of the pension (BVG
	// Art. 37 para. 4 let. b). Only the rules name it.
	FundCapital = "fund_capital"
	// FundConsent: capital is only paid out with the written consent of the spouse or registered partner (BVG
	// Art. 37a para. 1).
	FundConsent = "fund_consent"
	// VestedConsent: the same for vested benefits paid out as capital (FZV Art. 16 para. 3).
	VestedConsent = "fz_consent"
)

// Ages and spans of the rules above, in months.
const (
	registerFrom  = 4
	registerUntil = 3
	deferWithin   = 12
	fundEarliest  = 58 * 12
	fundLatest    = 70 * 12
	tiedSpan      = 5 * 12
)

// Subject is a person as the list needs it.
type Subject struct {
	ahv.Subject
	// Fund, Pillar3a and Vested say what the person has, Forecast that the AHV forecast is at hand.
	Fund     bool
	Pillar3a bool
	Vested   bool
	Forecast bool
}

// Entry is one thing with a date.
type Entry struct {
	Code string `json:"code"`
	// Month is the month it falls in (YYYY-MM); Until is set when it is a span of months.
	Month string `json:"month"`
	Until string `json:"until,omitempty"`
	// State says where the entry stands on the day the list is read; empty while it lies ahead.
	State string `json:"state,omitempty"`

	at int
}

// The states of an entry.
const (
	// Over: the month, or the span's last one, has passed; for something that opened, so has the time it was open.
	Over = "over"
	// Since: it opened in its month and is still open.
	Since = "since"
	// Reached: it began in its month, like a pension.
	Reached = "reached"
)

// Person is one person's list.
type Person struct {
	// Draw is the time the AHV dates follow: early, reference or late (package ahv). Flexible is false for whom
	// drawing earlier or later is not worked out, whatever was chosen.
	Draw     string `json:"draw"`
	Flexible bool   `json:"flexible"`
	// Dates are in the order of their months, Open the codes of what has no date here.
	Dates []Entry  `json:"dates"`
	Open  []string `json:"open"`
}

// List answers the person's list; nil for someone whose date of birth or sex is not known. joint says the person is
// married or a registered partner, now is the day the list is read, in the time zone the household lives in.
func List(s *Subject, joint bool, now time.Time) *Person {
	if s == nil {
		return nil
	}
	t, ok := s.Timing()
	if !ok {
		return nil
	}
	today := now.Year()*12 + int(now.Month()) - 1
	res := &Person{Draw: t.Kind, Flexible: t.Flexible, Dates: []Entry{}, Open: []string{}}
	add := func(code string, from, until int, state string) {
		e := Entry{Code: code, Month: ahv.Month(from), State: state, at: from}
		if until > from {
			e.Until = ahv.Month(until)
		}
		res.Dates = append(res.Dates, e)
	}
	// by is something to do within the months from..until: over once the last one has passed.
	by := func(code string, from, until int) {
		state := ""
		if until < today {
			state = Over
		}
		add(code, from, until, state)
	}
	// opens is something possible from month m until the month closes: over only once that has passed.
	opens := func(code string, m, closes int) {
		state := ""
		switch {
		case closes < today:
			state = Over
		case m <= today:
			state = Since
		}
		add(code, m, m, state)
	}
	// begins is something that starts in month m and goes on.
	begins := func(code string, m int) {
		state := ""
		if m <= today {
			state = Reached
		}
		add(code, m, m, state)
	}
	// reached is the month the reference age is reached in: the pension starts the month after.
	reached := t.Reference - 1
	birth := reached - t.Age

	if !s.Forecast {
		res.Open = append(res.Open, AHVForecast)
	}
	if t.Flexible {
		// The last early pension starts the month before the reference one, registered the month before that.
		opens(AHVEarliest, t.Reference-ahv.MaxEarly, t.Reference-2)
	}
	// Deferring is still open to whoever has not chosen to draw early. Entries of one month keep this order: the
	// declaration comes before the call.
	if t.Flexible && t.Kind != ahv.Early {
		by(AHVDefer, reached+deferWithin, reached+deferWithin)
	}
	switch t.Kind {
	case ahv.Early:
		by(AHVRegister, t.Start-registerFrom, t.Start-registerUntil)
		by(AHVApply, t.Start-1, t.Start-1)
		begins(AHVStart, t.Start)
	case ahv.Late:
		by(AHVCall, t.Start-1, t.Start-1)
		begins(AHVStart, t.Start)
		// Deferred to the end, the start is the latest one already.
		if latest := t.Reference + ahv.MaxLate; t.Start < latest {
			by(AHVLatest, latest, latest)
		}
	default:
		// At the reference age the leaflet counts from the month it is reached in, not from the first pension.
		by(AHVRegister, reached-registerFrom, reached-registerUntil)
	}
	by(AHVContributions, reached, reached)
	begins(AHVReference, t.Reference)

	if s.Fund {
		opens(FundEarliest, birth+fundEarliest, birth+fundLatest)
		by(FundLatest, birth+fundLatest, birth+fundLatest)
		res.Open = append(res.Open, FundCapital)
		if joint {
			res.Open = append(res.Open, FundConsent)
		}
	}
	if s.Pillar3a {
		opens(Pillar3aEarliest, reached-tiedSpan, reached+tiedSpan)
		begins(Pillar3aDue, reached)
		by(Pillar3aLatest, reached+tiedSpan, reached+tiedSpan)
	}
	if s.Vested {
		opens(VestedEarliest, reached-tiedSpan, reached+tiedSpan)
		begins(VestedDue, reached)
		by(VestedLatest, reached+tiedSpan, reached+tiedSpan)
		if joint {
			res.Open = append(res.Open, VestedConsent)
		}
	}
	slices.SortStableFunc(res.Dates, func(a, b Entry) int { return a.at - b.at })
	return res
}
