package tax

import "testing"

func TestUri(t *testing.T) {
	// Worked by hand from StG Art. 45; there is no official example.
	var number int
	for _, m := range Municipalities("UR") {
		if m.Name == "Altdorf (UR)" {
			number = m.Number
		}
	}
	altdorf := uriMunicipal().byNumber[number]
	if altdorf == nil || altdorf.Municipality != 95_00 || altdorf.Church[Catholic] != 82_00 ||
		altdorf.Church[Reformed] != 115_00 {
		t.Fatalf("Altdorf: %+v", altdorf)
	}
	// 400 000: the canton's and the municipality's 1.9 percent are 7 600.00 each, the municipality at 95 percent
	// gives 7 220.00; the Catholic parish's 0.5 percent is 2 000.00, at 82 percent 1 640.00, the Reformed at 115
	// percent 2 300.00.
	canton, municipality, church := uri(400_000, false, 2026, altdorf, []string{Catholic})
	if canton != 760_000 || municipality != 722_000 || church != 164_000 {
		t.Errorf("Catholic: %d, %d, %d", canton, municipality, church)
	}
	if _, _, church = uri(400_000, false, 2026, altdorf, []string{Reformed}); church != 230_000 {
		t.Errorf("Reformed: %d", church)
	}
	// One rate whatever the household.
	if canton, municipality, church = uri(400_000, true, 2026, altdorf, nil); canton != 760_000 ||
		municipality != 722_000 || church != 0 {
		t.Errorf("married: %d, %d, %d", canton, municipality, church)
	}
}
