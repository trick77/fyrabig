// Package profile is the household's profile: what the entry conversation asks, as codes rather than display text,
// so the stored document does not depend on the language it was answered in.
package profile

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Profile is the one document an installation stores.
type Profile struct {
	// Revision counts the saves, 0 for a profile never saved. A save carries the revision it was made from and is
	// refused when the stored one has moved on: two browsers must not overwrite each other's answers unseen. It is
	// the store's column, not part of the document.
	Revision int64 `json:"revision"`
	// Language is the UI language the household chose; empty until it did (the UI then follows the browser).
	Language string `json:"language"`
	// Started is set once the conversation's opening was confirmed, Completed once every question was answered:
	// from then on the UI shows its menu.
	Started   bool    `json:"started"`
	Completed bool    `json:"completed"`
	Answers   Answers `json:"answers"`
}

// Answers holds one field per question; a zero field is a question not answered yet. The "2" fields are the
// partner's.
type Answers struct {
	Name         string `json:"name,omitempty"`
	Birth        string `json:"birth,omitempty"`
	Household    string `json:"household,omitempty"`
	PartnerName  string `json:"partnerName,omitempty"`
	PartnerBirth string `json:"partnerBirth,omitempty"`
	Canton       string `json:"canton,omitempty"`
	Work         string `json:"work,omitempty"`
	Pensum       string `json:"pensum,omitempty"`
	Work2        string `json:"work2,omitempty"`
	Pensum2      string `json:"pensum2,omitempty"`
	When         string `json:"when,omitempty"`
	When2        string `json:"when2,omitempty"`
	// Inventory is what pension assets and wealth exist, Docs which documents are at hand: ticked only, no amounts.
	Inventory *Groups `json:"inventory,omitempty"`
	Docs      *Groups `json:"docs,omitempty"`
	// Concerns is a pointer because an empty list is an answer ("nothing in particular").
	Concerns *[]string `json:"concerns,omitempty"`
}

// Groups is a multiple choice asked per person. Pension assets and their documents belong to one person; home,
// savings and the tax return to the household. Someone planning alone answers all of it under Me; an unmarried couple
// has a tax return each, under Me and Partner.
type Groups struct {
	Me      []string `json:"me"`
	Partner []string `json:"partner,omitempty"`
	Shared  []string `json:"shared,omitempty"`
}

// The codes each choice takes. The UI holds the same lists (ui/src/entry/questions.ts).
var (
	languages  = []string{"de", "fr", "it", "en"}
	households = []string{"single", "married", "registered", "unmarried"}
	cantons    = []string{"AG", "AI", "AR", "BE", "BL", "BS", "FR", "GE", "GL", "GR", "JU", "LU", "NE", "NW", "OW",
		"SG", "SH", "SO", "SZ", "TG", "TI", "UR", "VD", "VS", "ZG", "ZH"}
	works   = []string{"employed", "self_employed", "both", "none"}
	pensums = []string{"100", "80-90", "50-70", "under-50"}
	whens   = []string{"early", "regular", "later", "gradual", "unknown"}

	inventoryPerson = []string{"pk", "fz", "3a", "life"}
	inventoryShared = []string{"home", "savings"}
	docsPerson      = []string{"pk_statement", "pk_rules", "ahv_account", "ahv_forecast", "3a_statements"}
	docsShared      = []string{"tax_return"}
	concerns        = []string{"enough", "form", "early", "taxes", "partner", "deadlines"}
)

// Input limits: sanity bounds on what the form sends, not rules of pension law.
const (
	maxName      = 80
	minBirthYear = 1930
	maxBirthYear = 2010
)

// Normalize trims the free text and fills the lists a client may leave out, so the stored document has one shape.
func (p *Profile) Normalize() {
	p.Answers.Name = strings.TrimSpace(p.Answers.Name)
	p.Answers.PartnerName = strings.TrimSpace(p.Answers.PartnerName)
	for _, g := range []*Groups{p.Answers.Inventory, p.Answers.Docs} {
		if g != nil && g.Me == nil {
			g.Me = []string{}
		}
	}
}

// Validate reports every field that holds something no question offers. It checks values, not the conversation's
// flow: which questions apply to whom is the UI's.
func (p *Profile) Validate() error {
	a := p.Answers
	checks := []error{
		revision(p.Revision),
		oneOf("language", p.Language, languages),
		name("answers.name", a.Name),
		birth("answers.birth", a.Birth),
		oneOf("answers.household", a.Household, households),
		name("answers.partnerName", a.PartnerName),
		birth("answers.partnerBirth", a.PartnerBirth),
		oneOf("answers.canton", a.Canton, cantons),
		oneOf("answers.work", a.Work, works),
		oneOf("answers.pensum", a.Pensum, pensums),
		oneOf("answers.work2", a.Work2, works),
		oneOf("answers.pensum2", a.Pensum2, pensums),
		oneOf("answers.when", a.When, whens),
		oneOf("answers.when2", a.When2, whens),
		groups("answers.inventory", a.Inventory, inventoryPerson, inventoryShared),
		groups("answers.docs", a.Docs, docsPerson, docsShared),
	}
	if a.Concerns != nil {
		checks = append(checks, subset("answers.concerns", *a.Concerns, concerns))
	}
	return errors.Join(checks...)
}

func revision(v int64) error {
	if v < 0 {
		return errors.New("revision: below zero")
	}
	return nil
}

func oneOf(field, v string, allowed []string) error {
	if v == "" || slices.Contains(allowed, v) {
		return nil
	}
	return fmt.Errorf("%s: unknown value", field)
}

func name(field, v string) error {
	if utf8.RuneCountInString(v) > maxName {
		return fmt.Errorf("%s: longer than %d characters", field, maxName)
	}
	if strings.ContainsFunc(v, func(r rune) bool { return r < ' ' || r == 0x7f }) {
		return fmt.Errorf("%s: control character", field)
	}
	return nil
}

func birth(field, v string) error {
	if v == "" {
		return nil
	}
	d, err := time.Parse(time.DateOnly, v)
	if err != nil {
		return fmt.Errorf("%s: not a date (YYYY-MM-DD)", field)
	}
	if d.Year() < minBirthYear || d.Year() > maxBirthYear {
		return fmt.Errorf("%s: year outside %d to %d", field, minBirthYear, maxBirthYear)
	}
	return nil
}

func groups(field string, g *Groups, person, shared []string) error {
	if g == nil {
		return nil
	}
	return errors.Join(
		subset(field+".me", g.Me, slices.Concat(person, shared)),
		// The household's own under a person too: an unmarried couple files two tax returns.
		subset(field+".partner", g.Partner, slices.Concat(person, shared)),
		subset(field+".shared", g.Shared, shared),
	)
}

func subset(field string, vs, allowed []string) error {
	seen := map[string]bool{}
	for _, v := range vs {
		if !slices.Contains(allowed, v) {
			return fmt.Errorf("%s: unknown value", field)
		}
		if seen[v] {
			return fmt.Errorf("%s: value given twice", field)
		}
		seen[v] = true
	}
	return nil
}
