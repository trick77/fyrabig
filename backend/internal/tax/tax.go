// Package tax works out the tax on drawing pension assets as capital: pension fund, vested benefits and pillar 3a.
// Federation, canton, municipality and church each levy it apart from all other income, on what falls due in one
// tax year together, which is why the years the assets are drawn in matter. It compares the household's own plan
// with drawing everything in one year; it recommends nothing. Every figure of law in here stands next to its source
// and the year it holds for; tomorrow's years are worked out with today's law.
package tax

import (
	"cmp"
	"slices"
)

// The owners of an asset. Pension assets belong to one person, never to the household.
const (
	Me      = "me"
	Partner = "partner"
)

// The kinds of pension assets a capital benefit comes from. All are taxed alike; the kind is the household's label.
const (
	Fund     = "pk"
	Vested   = "fz"
	Pillar3a = "3a"
)

// Kinds and Owners list the codes a profile may hold.
var (
	Kinds  = []string{Fund, Vested, Pillar3a}
	Owners = []string{Me, Partner}
)

// Asset is one pot the household means to draw as capital.
type Asset struct {
	// ID tells the pots of one household apart, whatever their order: the client gives each a number of its own.
	ID    int    `json:"id"`
	Owner string `json:"owner"`
	Kind  string `json:"kind"`
	// Label is the household's own name for it ("3a at the bank").
	Label string `json:"label,omitempty"`
	// Amount in whole francs, Year the calendar year it is drawn in; a zero is a field not entered yet.
	Amount int64 `json:"amount"`
	Year   int   `json:"year"`
}

// Inputs is what the household entered. It is stored with the profile.
type Inputs struct {
	// Municipality is the BFS number of the municipality of residence, 0 until chosen.
	Municipality int `json:"municipality,omitempty"`
	// Confession and PartnerConfession decide on the church tax; empty until chosen.
	Confession        string `json:"confession,omitempty"`
	PartnerConfession string `json:"partnerConfession,omitempty"`
	// Parent and PartnerParent are set for someone who lives with children in one household and bears most of
	// their upkeep: taxed alone, such a person has the tariff of married couples (see unit). They say nothing of
	// spouses, who have that tariff anyway.
	Parent        bool    `json:"parent,omitempty"`
	PartnerParent bool    `json:"partnerParent,omitempty"`
	Assets        []Asset `json:"assets"`
}

// Household is what the calculation needs of the entry conversation.
type Household struct {
	// Canton is the two-letter code of the canton of residence.
	Canton string
	// Couple is set when two people are planned, Joint when they are taxed together: married or in a registered
	// partnership.
	Couple, Joint bool
	// People is who draws, by owner (Me, Partner): what a canton needs that converts a benefit into a pension.
	People map[string]Person
}

// Person is what the entry conversation knows of someone planned: the year of birth, 0 when it is not known, and
// the sex, Female or Male, empty when it is not known.
type Person struct {
	Born int
	Sex  string
}

// The sexes a Person may have.
const (
	Female = "female"
	Male   = "male"
)

// known is whether both are known.
func (p Person) known() bool {
	return p.Born > 0 && (p.Sex == Female || p.Sex == Male)
}

// benefit is what one person draws in one tax year, with their age in it: the year less the year of birth.
type benefit struct {
	amount int64
	age    int
	female bool
}

// Levels is a tax by who levies it, in whole francs. Total is the sum of the four as shown, so the columns add up.
type Levels struct {
	Federal      int64 `json:"federal"`
	Canton       int64 `json:"canton"`
	Municipality int64 `json:"municipality"`
	Church       int64 `json:"church"`
	Total        int64 `json:"total"`
}

func (l *Levels) add(o Levels) {
	l.Federal += o.Federal
	l.Canton += o.Canton
	l.Municipality += o.Municipality
	l.Church += o.Church
	l.Total += o.Total
}

// Year is what one tax year costs: everything drawn in it, and the tax on it.
type Year struct {
	Year   int   `json:"year"`
	Amount int64 `json:"amount"`
	Levels
}

// Variant is one way of spreading the withdrawals.
type Variant struct {
	Years []Year `json:"years"`
	// Amount and the levels are the sums over the years.
	Amount int64 `json:"amount"`
	Levels
}

// Editions says which years' figures the result was worked out with.
type Editions struct {
	// Federal and Canton are the tax years of the latest tariffs that went into the result: those of the last year
	// something is drawn in, and the latest on record as long as nothing is. An earlier year of a plan may have
	// been worked out with an earlier tariff. Canton is 0 for a canton whose tariff is not in yet.
	Federal int `json:"federal"`
	Canton  int `json:"canton,omitempty"`
	// Multipliers is the tax year of the municipality's and the churches' multipliers.
	Multipliers int `json:"multipliers,omitempty"`
}

// Result is the comparison; Plan and Together are nil until an asset has an amount and a year.
type Result struct {
	// Plan is the household's own years, Together everything in the first of them.
	Plan     *Variant `json:"plan,omitempty"`
	Together *Variant `json:"together,omitempty"`
	// Cantonal is set when the canton's tariff is in: without it only the federal tax is worked out. Municipal is
	// set when the municipality's and the churches' multipliers went in too.
	Cantonal  bool `json:"cantonal"`
	Municipal bool `json:"municipal"`
	// Church is set when the church tax is in for everyone taxed: the multipliers, and a confession chosen for each.
	// Without one that person's share of it is missing.
	Church bool `json:"church"`
	// Churchless is set for a canton whose churches levy no tax: there is none to work out, whatever the confession.
	Churchless bool `json:"churchless,omitempty"`
	// Unrecorded is set when a church of a chosen confession levies a tax on capital benefits that is not on
	// record here; Church is false then.
	Unrecorded bool `json:"unrecorded,omitempty"`
	// NeedsBirth is set for a canton whose tax depends on the age and sex of whoever draws when one of them is not
	// known: Cantonal is false then.
	NeedsBirth bool `json:"needsBirth,omitempty"`
	// Varies is set for a municipality whose parts levy differently (Multipliers.Varies).
	Varies   bool     `json:"varies,omitempty"`
	Editions Editions `json:"editions"`
}

// canton works out one canton's taxes on the capital benefits of one tax year, in Rappen: the canton's own, the
// municipality's and the churches'. m is nil as long as no municipality is chosen. A canton is code, not a table:
// they differ in how they tax, not only in what.
type canton struct {
	tax func(amount int64, married bool, year int, m *Multipliers, confessions []string) (canton, municipality, church int64)
	// each takes the place of tax for a canton that needs to know who draws what: one that taxes each person apart,
	// or converts a benefit into a pension by age and sex.
	each func(b []benefit, married bool, year int, m *Multipliers, confessions []string) (canton, municipality, church int64)
	// ages is set for a canton whose tax depends on the age and sex of whoever draws.
	ages bool
	// unrecorded is the confessions whose church tax on capital benefits is not on record.
	unrecorded []string
	// rates is the multipliers of its municipalities and the tax year they are of.
	rates func() rates
	// tariff is the tax year of the tariff a year is worked out with.
	tariff func(year int) int
	// churchless is a canton whose churches levy no tax.
	churchless bool
	// taxable is what the canton taxes of one year's benefits, given by person, where that is not their sum: a
	// limit below which one person's benefits stay free. Nil for a canton that taxes the sum.
	taxable func(byPerson []int64) int64
	// spousesOnly is a canton that gives what spouses have to spouses alone, not to a parent taxed alone.
	spousesOnly bool
}

var cantons = map[string]canton{
	"AG": {tax: aargau, rates: aargauRates, tariff: func(year int) int { return edition(aargauTariffs, year) }},
	"AR": {tax: appenzellOuter, rates: appenzellOuterRates, tariff: func(year int) int { return edition(appenzellOuterTariffs, year) }},
	"BE": {tax: bern, rates: bernRates, tariff: func(year int) int { return edition(bernTariffs, year) }, taxable: bernTaxable},
	"BL": {
		each: baselLand, rates: baselLandRates, tariff: func(year int) int { return edition(baselLandTariffs, year) },
		unrecorded: []string{Reformed, ChristCatholic},
	},
	"BS": {
		each: baselCity, rates: baselCityRates, tariff: func(year int) int { return edition(baselCityTariffs, year) },
		unrecorded: []string{Reformed, Catholic, ChristCatholic},
	},
	"LU": {tax: lucerne, rates: lucerneRates, tariff: func(year int) int { return edition(lucerneTariffs, year) }},
	"NE": {
		tax: neuchatel, rates: neuchatelRates, tariff: func(year int) int { return edition(neuchatelTariffs, year) },
		churchless: true, spousesOnly: true,
	},
	"NW": {tax: nidwalden, rates: nidwaldenRates, tariff: func(year int) int { return edition(nidwaldenTariffs, year) }},
	"TI": {
		each: ticino, rates: ticinoRates, tariff: func(year int) int { return edition(ticinoTariffs, year) }, ages: true,
		unrecorded: []string{Reformed, Catholic, ChristCatholic},
	},
	"UR": {tax: uri, rates: uriMunicipal, tariff: func(year int) int { return edition(uriRates, year) }},
	"GE": {tax: geneva, rates: genevaRates, tariff: func(year int) int { return edition(genevaTariffs, year) }, churchless: true},
	"FR": {tax: fribourg, rates: fribourgRates, tariff: func(year int) int { return edition(fribourgTariffs, year) }},
	"GL": {tax: glarus, rates: glarusMunicipal, tariff: func(year int) int { return edition(glarusRates, year) }},
	"GR": {tax: grisons, rates: grisonsRates, tariff: func(year int) int { return edition(grisonsTariffs, year) }},
	"JU": {tax: jura, rates: juraMunicipal, tariff: func(year int) int { return edition(juraTariffs, year) }},
	"OW": {tax: obwalden, rates: obwaldenMunicipal, tariff: func(year int) int { return edition(obwaldenRates, year) }},
	"SG": {tax: stGallen, rates: stGallenParishes, tariff: func(year int) int { return edition(stGallenRates, year) }},
	"SH": {tax: schaffhausen, rates: schaffhausenRates, tariff: func(year int) int { return edition(schaffhausenTariffs, year) }},
	"SO": {tax: solothurn, rates: solothurnRates, tariff: func(year int) int { return edition(solothurnTariffs, year) }},
	"TG": {tax: thurgau, rates: thurgauMunicipal, tariff: func(year int) int { return edition(thurgauRates, year) }},
	"VD": {tax: vaud, rates: vaudRates, tariff: func(year int) int { return edition(vaudTariffs, year) }, churchless: true, spousesOnly: true},
	"ZH": {tax: zurich, rates: zurichRates, tariff: func(year int) int { return edition(zurichTariffs, year) }},
}

// anyYear stands for no year in particular: its edition is the latest on record.
const anyYear = 9999

// unit is who is taxed as one: a person, or a couple taxed jointly. amounts is what each of them draws in a year,
// by year and owner.
//
// parent is a person taxed alone who lives with children and bears most of their upkeep. The tariff of married
// couples holds for such a person too: DBG Art. 38 para. 2 with Art. 36 para. 2bis first sentence (not the second:
// no reduction per child); Zurich StG § 35 paras. 2 and 2bis (ZStB 22.1 no. 4); Bern StG Art. 44 para. 2; Aargau
// StG § 43 para. 2; St. Gallen StG Art. 52 para. 3; Geneva LIPP art. 45 para. 3 with art. 41 para. 3; Ticino LT
// art. 35 para. 2 (circolare 18/2020: one parent only). All as they stand on 1 January 2026, read 11 December 2026.
// Lucerne and Basel-Landschaft tax capital benefits at one rate whatever the civil status. Left out, so that such a
// person is worked out as everyone else: those who support someone other than a child (Confederation, Bern,
// St. Gallen, Geneva, Ticino), Geneva's rate of
// 55.56 percent for parents who share the upkeep (art. 41 para. 4), and the limits Geneva sets on a child's own
// income (art. 39 para. 2). Vaud's art. 49 para. 4 gives the spouses' quotient to spouses and says nothing of a
// parent taxed alone: there the flag changes nothing.
type unit struct {
	married     bool
	parent      bool
	confessions []string
	amounts     map[int]map[string]int64
}

// Compare works out both variants. Assets without an amount or a year are left out, as are a partner's where no
// partner is planned.
func Compare(in Inputs, h Household) Result {
	res := Result{Editions: Editions{Federal: edition(federalTariffs, anyYear)}}
	c, cantonal := cantons[h.Canton]
	var m *Multipliers
	if cantonal {
		res.Cantonal = true
		res.Editions.Canton = c.tariff(anyYear)
		// A municipality of another canton is one chosen before the household moved.
		if mun, ok := directory().byNumber[in.Municipality]; ok && mun.canton == h.Canton {
			m = c.rates().byNumber[in.Municipality]
		}
		if m != nil {
			res.Municipal, res.Varies = true, m.Varies
			res.Editions.Multipliers = c.rates().year
		}
		res.Churchless = c.churchless
	}

	units := map[string]*unit{}
	first, last := 0, 0
	for _, a := range in.Assets {
		if a.Amount <= 0 || a.Year <= 0 || a.Owner == Partner && !h.Couple {
			continue
		}
		key := a.Owner
		if h.Joint {
			key = ""
		}
		u := units[key]
		if u == nil {
			u = &unit{married: h.Joint, amounts: map[int]map[string]int64{}}
			switch {
			case h.Joint:
				u.confessions = []string{in.Confession, in.PartnerConfession}
			case a.Owner == Partner:
				u.confessions, u.parent = []string{in.PartnerConfession}, in.PartnerParent
			default:
				u.confessions, u.parent = []string{in.Confession}, in.Parent
			}
			units[key] = u
		}
		if u.amounts[a.Year] == nil {
			u.amounts[a.Year] = map[string]int64{}
		}
		u.amounts[a.Year][a.Owner] += a.Amount
		if first == 0 || a.Year < first {
			first = a.Year
		}
		last = max(last, a.Year)
	}
	if len(units) == 0 {
		return res
	}
	if cantonal && c.ages {
		// Without the age and sex of whoever draws, such a canton's tax cannot be worked out: the federal tax alone.
		for _, a := range in.Assets {
			if a.Amount > 0 && a.Year > 0 && (a.Owner == Me || h.Couple) && !h.People[a.Owner].known() {
				cantonal, m = false, nil
				res.Cantonal, res.Municipal, res.Varies, res.NeedsBirth = false, false, false, true
				res.Editions.Canton, res.Editions.Multipliers = 0, 0
			}
		}
	}
	res.Church = res.Municipal
	for _, u := range units {
		if !res.Churchless && slices.Contains(u.confessions, "") {
			res.Church = false
		}
		// Said only once every confession is chosen: until then the one missing is what to say.
		if cantonal && !slices.Contains(u.confessions, "") && slices.ContainsFunc(u.confessions, func(k string) bool { return slices.Contains(c.unrecorded, k) }) {
			res.Church, res.Unrecorded = false, true
		}
	}
	res.Editions.Federal = edition(federalTariffs, last)
	if cantonal {
		res.Editions.Canton = c.tariff(last)
	}

	levy := func(byOwner map[string]int64, u *unit, year int) (amount int64, l Levels) {
		// By owner, in a fixed order: a canton's tax must not depend on the order of a map.
		var byPerson []int64
		var each []benefit
		for _, owner := range Owners {
			a, ok := byOwner[owner]
			if !ok {
				continue
			}
			amount += a
			byPerson = append(byPerson, a)
			p := h.People[owner]
			each = append(each, benefit{amount: a, age: year - p.Born, female: p.Sex == Female})
		}
		l.Federal = francs(federal(amount, u.married || u.parent, year))
		if cantonal {
			married := u.married || u.parent && !c.spousesOnly
			var ct, mu, ch int64
			switch {
			case c.each != nil:
				ct, mu, ch = c.each(each, married, year, m, u.confessions)
			case c.taxable != nil:
				ct, mu, ch = c.tax(c.taxable(byPerson), married, year, m, u.confessions)
			default:
				ct, mu, ch = c.tax(amount, married, year, m, u.confessions)
			}
			l.Canton, l.Municipality, l.Church = francs(ct), francs(mu), francs(ch)
		}
		l.Total = l.Federal + l.Canton + l.Municipality + l.Church
		return amount, l
	}
	variant := func(year func(int) int) *Variant {
		byYear := map[int]*Year{}
		for _, u := range units {
			sums := map[int]map[string]int64{}
			for y, byOwner := range u.amounts {
				if sums[year(y)] == nil {
					sums[year(y)] = map[string]int64{}
				}
				for owner, amount := range byOwner {
					sums[year(y)][owner] += amount
				}
			}
			for y, byOwner := range sums {
				entry := byYear[y]
				if entry == nil {
					entry = &Year{Year: y}
					byYear[y] = entry
				}
				amount, levels := levy(byOwner, u, y)
				entry.Amount += amount
				entry.add(levels)
			}
		}
		v := &Variant{}
		for _, entry := range byYear {
			v.Years = append(v.Years, *entry)
			v.Amount += entry.Amount
			v.add(entry.Levels)
		}
		slices.SortFunc(v.Years, func(a, b Year) int { return cmp.Compare(a.Year, b.Year) })
		return v
	}
	res.Plan = variant(func(y int) int { return y })
	res.Together = variant(func(int) int { return first })
	return res
}

// francs rounds Rappen to whole francs, half a franc up.
func francs(rappen int64) int64 {
	return (rappen + 50) / 100
}
