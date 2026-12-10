package tax

// step is one line of the federal tariff: for From francs of income the tax is Base, and Per more for each further
// 100 francs. Base and Per are in Rappen.
type step struct {
	From      int64
	Base, Per int64
}

// federalTariff is the tariff of the direct federal tax for one tax year: DBG (SR 642.11) Art. 36 para. 1 for
// persons taxed alone, para. 2 for married couples. The EFD moves the steps with the cost of living (Art. 39), so
// the article reads differently from year to year.
type federalTariff struct {
	Single, Married []step
}

// federalTariffs holds Art. 36 as it reads for each tax year, copied from the consolidated text on
// fedlex.admin.ch. A year after the last one known is worked out with the last, one before the first with the first.
var federalTariffs = map[int]federalTariff{
	// Version in force 1 January 2026: Art. 2 paras. 1 and 2 of the EFD's ordinance of 10 September 2025 on the
	// cold progression (AS 2025 579).
	2026: {
		Single: []step{
			{15_200, 0, 77}, {33_200, 138_60, 88}, {43_500, 229_20, 264}, {58_000, 612_00, 297},
			{76_200, 1_152_50, 594}, {82_100, 1_502_95, 660}, {108_900, 3_271_75, 880},
			{141_500, 6_140_55, 1100}, {185_100, 10_936_55, 1320},
			// The article names 793 900 and 794 000 one after the other: the one step between them is its own.
			{793_900, 91_298_15, 1185}, {794_000, 91_310_00, 1150},
		},
		Married: []step{
			{29_700, 0, 100}, {53_400, 237_00, 200}, {61_300, 395_00, 300}, {79_100, 929_00, 400},
			{94_900, 1_561_00, 500}, {108_700, 2_251_00, 600}, {120_600, 2_965_00, 700},
			{130_500, 3_658_00, 800}, {138_400, 4_290_00, 900}, {144_300, 4_821_00, 1000},
			{148_300, 5_221_00, 1100}, {150_400, 5_452_00, 1200}, {152_400, 5_692_00, 1300},
			{941_300, 108_249_00, 1200}, {941_400, 108_261_00, 1150},
		},
	},
	// Version in force 1 January 2027: Art. 2 paras. 1 and 2 of the EFD's ordinance of 11 September 2026 on the
	// cold progression (AS 2026 486).
	2027: {
		Single: []step{
			{15_300, 0, 77}, {33_400, 139_35, 88}, {43_700, 229_95, 264}, {58_300, 615_35, 297},
			{76_500, 1_155_85, 594}, {82_400, 1_506_30, 660}, {109_400, 3_288_30, 880},
			{142_200, 6_174_70, 1100}, {185_900, 10_981_70, 1320},
			{797_400, 91_699_70, 1280}, {797_500, 91_712_50, 1150},
		},
		Married: []step{
			{29_900, 0, 100}, {53_700, 238_00, 200}, {61_600, 396_00, 300}, {79_500, 933_00, 400},
			{95_400, 1_569_00, 500}, {109_200, 2_259_00, 600}, {121_200, 2_979_00, 700},
			{131_100, 3_672_00, 800}, {139_100, 4_312_00, 900}, {145_000, 4_843_00, 1000},
			{149_000, 5_243_00, 1100}, {151_100, 5_474_00, 1200}, {153_100, 5_714_00, 1300},
			{945_900, 108_778_00, 1200}, {946_000, 108_790_00, 1150},
		},
	},
}

// Capital benefits from pension schemes under the direct federal tax, DBG Art. 38 (as on fedlex.admin.ch, version
// of 2 September 2026; the versions published for 2027 to 2029 read the same): taxed apart from all other income
// with a full yearly tax (para. 1), for the year they came in (para. 1bis), at one fifth of the tariffs of Art. 36
// (para. 2), without the social deductions (para. 3).
const federalShare = 5

// federal is the direct federal tax on the capital benefits of one tax year, in Rappen.
func federal(amount int64, married bool, year int) int64 {
	t := federalTariffs[edition(federalTariffs, year)]
	steps := t.Single
	if married {
		steps = t.Married
	}
	var full int64
	for _, s := range steps {
		if amount < s.From {
			break
		}
		// The tariff moves in whole steps of 100 francs: what lies between two is not counted.
		full = s.Base + (amount-s.From)/100*s.Per
	}
	return full / federalShare
}

// edition is the year whose figures hold for year: the last known one up to it, and the first known one for a
// year before all of them. Today's law stands in for the years to come.
func edition[T any](known map[int]T, year int) int {
	first, best := 0, 0
	for y := range known {
		if first == 0 || y < first {
			first = y
		}
		if y <= year && y > best {
			best = y
		}
	}
	if best == 0 {
		return first
	}
	return best
}
