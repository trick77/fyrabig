package tax

import "testing"

func TestThurgau(t *testing.T) {
	// Thurgauer Steuerpraxis StP 39 Nr. 2, example: 765 000 to a single person gives a simple tax of 18 360.00
	// (2.4 percent), to a married person 15 300.00 (2 percent). The canton levies 109 percent of it.
	if canton, _, _ := thurgau(765_000, false, 2026, nil, nil); canton != 2_001_240 {
		t.Errorf("single: %d", canton)
	}
	if canton, _, _ := thurgau(765_000, true, 2026, nil, nil); canton != 1_667_700 {
		t.Errorf("married: %d", canton)
	}
	// Affeltrangen in 2026: its total is 260 without a church, 286 for the Reformed and 284 for the Catholic. Less
	// the canton's 109, the municipality levies 151 percent, the Reformed 26, the Catholic 24.
	affeltrangen := thurgauMunicipal().byNumber[4711]
	if affeltrangen == nil || affeltrangen.Municipality != 151_00 || affeltrangen.Church[Reformed] != 26_00 ||
		affeltrangen.Church[Catholic] != 24_00 || affeltrangen.Varies {
		t.Fatalf("Affeltrangen: %+v", affeltrangen)
	}
	// 765 000 at 2.4 percent, times 151 for the municipality and 26 for the Reformed parish.
	canton, municipality, church := thurgau(765_000, false, 2026, affeltrangen, []string{Reformed})
	if canton != 2_001_240 || municipality != 2_772_360 || church != 477_360 {
		t.Errorf("Affeltrangen: %d, %d, %d", canton, municipality, church)
	}
}
