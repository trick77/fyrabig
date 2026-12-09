package profile

import (
	"strings"
	"testing"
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
}
