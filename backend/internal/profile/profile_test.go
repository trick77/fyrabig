package profile

import (
	"strings"
	"testing"

	"github.com/trick77/fyrabig/backend/internal/ahv"
	"github.com/trick77/fyrabig/backend/internal/pension"
	"github.com/trick77/fyrabig/backend/internal/tax"
)

func full() Profile {
	none := []string{}
	return Profile{
		Language: "de", Started: true, Completed: true,
		Answers: Answers{
			Name: "Jan", Birth: "1968-03-12", Household: "married", PartnerName: "Maria", PartnerBirth: "1970-07-01",
			Canton: "BE", Work: "employed", Pensum: "100", Work2: "self_employed", Pensum2: "50-70",
			When: "regular", When2: "unknown",
			Inventory: &Groups{Me: []string{"pk", "3a"}, Partner: []string{"life"}, Shared: []string{"home"}},
			Docs:      &Groups{Me: []string{"pk_statement"}, Partner: []string{}, Shared: []string{"tax_return"}},
			Concerns:  &none,
		},
	}
}

func TestValidateAccepts(t *testing.T) {
	for name, p := range map[string]Profile{
		"empty": {},
		"full":  full(),
		"alone, household items under me": {Answers: Answers{
			Inventory: &Groups{Me: []string{"pk", "home", "savings"}},
			Docs:      &Groups{Me: []string{"ahv_forecast", "tax_return"}},
		}},
		"figures half entered": {Pension: &pension.Inputs{
			Share: 50, Return: 150,
			Me:      &pension.Person{Capital: 500_000},
			Partner: &pension.Person{Age: 64, Capital: 200_000, Pension: 11_000},
		}},
		"forecast half entered": {
			Answers: Answers{Sex: "female", PartnerSex: "male"},
			AHV: &ahv.Inputs{
				Me:      &ahv.Person{Early: 24, Late: 60},
				Partner: &ahv.Person{Pension: 2100, Early: 1, Late: 12, Choice: "late"},
			},
		},
		"withdrawals half entered": {Tax: &tax.Inputs{
			Municipality: 261, Confession: "reformed", PartnerConfession: "none",
			Assets: []tax.Asset{
				{ID: 2, Owner: "me", Kind: "pk", Label: "Pensionskasse", Amount: 400_000, Year: 2031},
				{ID: 1, Owner: "partner", Kind: "3a"},
			},
		}},
		// A municipality merged away since it was chosen stays storable: every save carries the whole document.
		"a municipality no longer in the directory": {Tax: &tax.Inputs{Municipality: 9998}},
		"unmarried, a tax return each": {Answers: Answers{
			Household: "unmarried",
			Docs:      &Groups{Me: []string{"tax_return"}, Partner: []string{"tax_return"}},
		}},
	} {
		if err := p.Validate(); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}

func TestValidateRejects(t *testing.T) {
	for field, change := range map[string]func(*Profile){
		"language":               func(p *Profile) { p.Language = "rm" },
		"answers.name":           func(p *Profile) { p.Answers.Name = strings.Repeat("ä", maxName+1) },
		"answers.partnerName":    func(p *Profile) { p.Answers.PartnerName = "Ma\nria" },
		"answers.birth":          func(p *Profile) { p.Answers.Birth = "12.03.1968" },
		"answers.partnerBirth":   func(p *Profile) { p.Answers.PartnerBirth = "1899-01-01" },
		"answers.household":      func(p *Profile) { p.Answers.Household = "Allein" },
		"answers.canton":         func(p *Profile) { p.Answers.Canton = "Bern" },
		"answers.work":           func(p *Profile) { p.Answers.Work = "x" },
		"answers.pensum":         func(p *Profile) { p.Answers.Pensum = "110" },
		"answers.work2":          func(p *Profile) { p.Answers.Work2 = "x" },
		"answers.pensum2":        func(p *Profile) { p.Answers.Pensum2 = "x" },
		"answers.when":           func(p *Profile) { p.Answers.When = "x" },
		"answers.when2":          func(p *Profile) { p.Answers.When2 = "x" },
		"answers.inventory.me":   func(p *Profile) { p.Answers.Inventory.Me = []string{"gold"} },
		"answers.docs.partner":   func(p *Profile) { p.Answers.Docs.Partner = []string{"home"} },
		"answers.docs.shared":    func(p *Profile) { p.Answers.Docs.Shared = []string{"pk_rules"} },
		"answers.concerns":       func(p *Profile) { p.Answers.Concerns = &[]string{"form", "form"} },
		"answers.inventory.me: ": func(p *Profile) { p.Answers.Inventory.Me = []string{"pk", "pk"} },
		"pension.share":          func(p *Profile) { p.Pension = &pension.Inputs{Share: 100} },
		"pension.return":         func(p *Profile) { p.Pension = &pension.Inputs{Share: 50, Return: -1} },
		"pension.me.age": func(p *Profile) {
			p.Pension = &pension.Inputs{Share: 50, Me: &pension.Person{Age: 49}}
		},
		"pension.me.capital": func(p *Profile) {
			p.Pension = &pension.Inputs{Share: 50, Me: &pension.Person{Capital: -1}}
		},
		"pension.partner.pension": func(p *Profile) {
			p.Pension = &pension.Inputs{Share: 50, Partner: &pension.Person{Capital: 1000, Pension: 1001}}
		},
		"answers.sex":        func(p *Profile) { p.Answers.Sex = "f" },
		"answers.partnerSex": func(p *Profile) { p.Answers.PartnerSex = "x" },
		"ahv.me.pension": func(p *Profile) {
			p.AHV = &ahv.Inputs{Me: &ahv.Person{Pension: 30_000, Early: 24, Late: 60}}
		},
		"ahv.me.early": func(p *Profile) {
			p.AHV = &ahv.Inputs{Me: &ahv.Person{Early: 25, Late: 60}}
		},
		"ahv.partner.late": func(p *Profile) {
			p.AHV = &ahv.Inputs{Partner: &ahv.Person{Early: 1, Late: 11}}
		},
		"ahv.partner.choice": func(p *Profile) {
			p.AHV = &ahv.Inputs{Partner: &ahv.Person{Early: 1, Late: 12, Choice: "never"}}
		},
		"tax.confession":        func(p *Profile) { p.Tax = &tax.Inputs{Confession: "pastafarian"} },
		"tax.partnerConfession": func(p *Profile) { p.Tax = &tax.Inputs{PartnerConfession: "x"} },
		"tax.municipality":      func(p *Profile) { p.Tax = &tax.Inputs{Municipality: 99_999} },
		"tax.assets":            func(p *Profile) { p.Tax = &tax.Inputs{Assets: make([]tax.Asset, maxAssets+1)} },
		"tax.assets[0].owner": func(p *Profile) {
			p.Tax = &tax.Inputs{Assets: []tax.Asset{{ID: 1, Owner: "shared", Kind: "pk"}}}
		},
		"tax.assets[0].id": func(p *Profile) {
			p.Tax = &tax.Inputs{Assets: []tax.Asset{{Owner: "me", Kind: "pk"}}}
		},
		// Two pots told apart by nothing.
		"tax.assets[1].id": func(p *Profile) {
			p.Tax = &tax.Inputs{Assets: []tax.Asset{{ID: 4, Owner: "me", Kind: "pk"}, {ID: 4, Owner: "me", Kind: "3a"}}}
		},
		"tax.assets[1].kind": func(p *Profile) {
			p.Tax = &tax.Inputs{Assets: []tax.Asset{{ID: 1, Owner: "me", Kind: "pk"}, {ID: 2, Owner: "me", Kind: "home"}}}
		},
		"tax.assets[0].label": func(p *Profile) {
			p.Tax = &tax.Inputs{Assets: []tax.Asset{{ID: 1, Owner: "me", Kind: "3a", Label: "at\tthe bank"}}}
		},
		"tax.assets[0].amount": func(p *Profile) {
			p.Tax = &tax.Inputs{Assets: []tax.Asset{{ID: 1, Owner: "me", Kind: "3a", Amount: -1}}}
		},
		"tax.assets[0].year": func(p *Profile) {
			p.Tax = &tax.Inputs{Assets: []tax.Asset{{ID: 1, Owner: "me", Kind: "3a", Year: 1999}}}
		},
	} {
		p := full()
		change(&p)
		err := p.Validate()
		if err == nil || !strings.HasPrefix(err.Error(), strings.TrimSuffix(field, ": ")+":") {
			t.Errorf("%s: err=%v, want it to name the field", field, err)
		}
	}
}

func TestValidateBirthYearBounds(t *testing.T) {
	for v, ok := range map[string]bool{"1930-01-01": true, "2010-12-31": true, "1929-12-31": false, "2011-01-01": false,
		"1968-02-30": false} {
		p := Profile{Answers: Answers{Birth: v}}
		if err := p.Validate(); (err == nil) != ok {
			t.Errorf("%s: err=%v, want ok=%v", v, err, ok)
		}
	}
}

func TestNormalize(t *testing.T) {
	p := Profile{Answers: Answers{Name: "  Jan ", PartnerName: " Maria", Inventory: &Groups{}, Docs: nil}}
	p.Normalize()
	if p.Answers.Name != "Jan" || p.Answers.PartnerName != "Maria" {
		t.Errorf("names not trimmed: %+v", p.Answers)
	}
	if p.Answers.Inventory.Me == nil {
		t.Error("inventory.me stays null: the UI would read it as not answered")
	}
	p = Profile{Tax: &tax.Inputs{}}
	p.Normalize()
	if p.Tax.Assets == nil {
		t.Error("tax.assets stays null")
	}
	p = Profile{Tax: &tax.Inputs{Assets: []tax.Asset{{Label: " 3a at the bank "}}}}
	p.Normalize()
	if p.Tax.Assets[0].Label != "3a at the bank" {
		t.Errorf("label not trimmed: %q", p.Tax.Assets[0].Label)
	}
}
