package tax

import "math/big"

// slice is one line of a progressive tariff: Rate, in hundredths of a percent, on the next Width francs. The last
// slice has no width. Several cantons print theirs this way ("für die weiteren"); those that print bounds are
// turned into widths by upTo.
type slice struct {
	Rate  int64
	Width int64
}

// scale is what progressive returns per Rappen: hundredths of a percent, undivided, so that nothing is rounded
// before a canton's own rule says so.
const scale = 10_000

// progressive is the tariff's tax on an amount in Rappen, times scale.
func progressive(amount int64, tariff []slice) int64 {
	var tax int64
	for _, s := range tariff {
		part := amount
		if s.Width > 0 && part > s.Width*100 {
			part = s.Width * 100
		}
		tax += part * s.Rate
		amount -= part
	}
	return tax
}

// bound is one line of a tariff printed by upper bounds: Rate on what lies above the line before and up to To
// francs. The last line has no bound.
type bound struct {
	Rate int64
	To   int64
}

// upTo turns bounds into slices.
func upTo(bounds ...bound) []slice {
	out := make([]slice, len(bounds))
	var below int64
	for i, b := range bounds {
		out[i] = slice{Rate: b.Rate}
		if b.To > 0 {
			out[i].Width = b.To - below
			below = b.To
		}
	}
	return out
}

// mulDiv is a*b/c, for products beyond 64 bits: a benefit in Rappen times a scaled tax.
func mulDiv(a, b, c int64) int64 {
	p := new(big.Int).Mul(big.NewInt(a), big.NewInt(b))
	return p.Quo(p, big.NewInt(c)).Int64()
}

// whole100 drops what an amount in Rappen has beyond whole hundreds of francs.
func whole100(amount int64) int64 {
	return amount / 100_00 * 100_00
}

// status is a tariff with its two columns.
type status struct {
	Single, Married []slice
}

func (s status) of(married bool) []slice {
	if married {
		return s.Married
	}
	return s.Single
}
