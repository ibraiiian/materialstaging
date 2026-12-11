package categorizer

import "testing"

func TestDetect(t *testing.T) {
	cases := []struct {
		name string
		want string
	}{
		{"Pipa PVC Rucika AW", "Pipa & Fitting"},
		{"Semen Tiga Roda", "Semen & Material Dasar"},
		{"Besi Hollow Galvanis", "Besi & Baja"},
		{"Cat Tembok Dulux Weathershield", "Cat & Pelapis"},
		{"Paku Payung 7cm", "Paku, Baut & Mur"},
		{"Kabel NYM Eterna", "Kelistrikan"},
		{"Pipa Conduit Clipsal", "Kelistrikan"},
		{"Triplek Meranti 9mm", "Kayu & Triplek"},
		{"Gergaji Kayu Stanley", "Alat Pertukangan"},
		{"Lem Fox Kuning", DefaultCategory},
		{"   ", DefaultCategory},
	}

	for _, tc := range cases {
		if got := Detect(tc.name); got != tc.want {
			t.Errorf("Detect(%q) = %q, want %q", tc.name, got, tc.want)
		}
	}
}

func TestIsValid(t *testing.T) {
	if !IsValid("Pipa & Fitting") {
		t.Fatal("expected Pipa & Fitting to be valid")
	}
	if !IsValid(DefaultCategory) {
		t.Fatal("expected DefaultCategory to be valid")
	}
	if IsValid("Kategori Fiktif") {
		t.Fatal("expected unknown category to be invalid")
	}
}
