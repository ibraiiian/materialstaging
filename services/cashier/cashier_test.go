package cashier

import "testing"

func TestCalculateSubtotal(t *testing.T) {
	cases := []struct {
		qty   float64
		price int64
		want  int64
	}{
		{1, 15000, 15000},
		{2, 45000, 90000},
		{0.5, 25000, 12500},
		{1.5, 13333, 20000},
		{2.25, 10000, 22500},
	}

	for _, tc := range cases {
		if got := CalculateSubtotal(tc.qty, tc.price); got != tc.want {
			t.Errorf("CalculateSubtotal(%v, %d) = %d, want %d", tc.qty, tc.price, got, tc.want)
		}
	}
}

func TestResolveCategory(t *testing.T) {
	if got := ResolveCategory("Pipa PVC Rucika", ""); got != "Pipa & Fitting" {
		t.Fatalf("auto category = %q", got)
	}
	if got := ResolveCategory("Pipa PVC Rucika", "Kelistrikan"); got != "Kelistrikan" {
		t.Fatalf("manual override = %q", got)
	}
	if got := ResolveCategory("Pipa PVC Rucika", "Kategori Tidak Valid"); got != "Pipa & Fitting" {
		t.Fatalf("invalid manual category should fallback to auto-detect, got %q", got)
	}
}
