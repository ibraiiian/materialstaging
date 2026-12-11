package normalizer

import "testing"

func TestNormalizeText(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"  Pipa   PVC  Rucika  ", "Pipa PVC Rucika"},
		{"   ", ""},
		{"Semen\tGresik\n50kg", "Semen Gresik 50kg"},
	}

	for _, tc := range cases {
		if got := NormalizeText(tc.in); got != tc.want {
			t.Errorf("NormalizeText(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestNormalizeSize(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"   ", ""},
		{"4X4", "4x4"},
		{"4 X 4", "4x4"},
		{"4 × 4", "4x4"},
		{"4 X 4 X 2", "4x4x2"},
		{"3/4 inch", `3/4"`},
		{"3/4 INCI", `3/4"`},
		{"1 in", `1"`},
		{"50 KG", "50kg"},
		{"12 MM", "12mm"},
		{"2.5 M", "2.5m"},
	}

	for _, tc := range cases {
		if got := NormalizeSize(tc.in); got != tc.want {
			t.Errorf("NormalizeSize(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestNormalizeUnit(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"", ""},
		{"  Batang  ", "batang"},
		{"PCS", "pcs"},
		{"M3", "m3"},
	}

	for _, tc := range cases {
		if got := NormalizeUnit(tc.in); got != tc.want {
			t.Errorf("NormalizeUnit(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestNormalizeItem(t *testing.T) {
	got := NormalizeItem("  Pipa   PVC Rucika ", " 3/4 INCH ", " Batang ")
	if got.Name != "Pipa PVC Rucika" {
		t.Fatalf("Name = %q", got.Name)
	}
	if got.Size != `3/4"` {
		t.Fatalf("Size = %q", got.Size)
	}
	if got.Unit != "batang" {
		t.Fatalf("Unit = %q", got.Unit)
	}
	if got.NormalizedName != "pipa pvc rucika" || got.NormalizedSize != `3/4"` || got.NormalizedUnit != "batang" {
		t.Fatalf("unexpected normalized keys: %+v", got)
	}
}
