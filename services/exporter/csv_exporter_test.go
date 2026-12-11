package exporter

import (
	"bytes"
	"encoding/csv"
	"strings"
	"testing"
	"time"

	"app/models"
	"app/services/revenue"
)

func TestBuildCSVIncludesUTF8BOMAndEscapesQuotes(t *testing.T) {
	updatedAt := time.Date(2026, 12, 11, 7, 30, 0, 0, time.UTC) // 14:30:00 WIB

	items := []models.StagingItem{
		{
			Name:        "Pipa PVC, Rucika",
			Size:        `3/4"`,
			Unit:        "batang",
			Category:    "Pipa & Fitting",
			LatestPrice: 45000,
			UpdatedAt:   updatedAt,
		},
		{
			Name:        "Semen Tiga Roda",
			Size:        "50kg",
			Unit:        "sak",
			Category:    "Semen & Material Dasar",
			LatestPrice: 68500,
			UpdatedAt:   updatedAt.In(revenue.WIB()),
		},
	}

	data, err := BuildCSV(items)
	if err != nil {
		t.Fatalf("BuildCSV error: %v", err)
	}

	if !bytes.HasPrefix(data, utf8BOM) {
		t.Fatal("expected UTF-8 BOM prefix")
	}

	stripped := strings.TrimPrefix(string(data), string(utf8BOM))
	records, err := csv.NewReader(strings.NewReader(stripped)).ReadAll()
	if err != nil {
		t.Fatalf("failed to parse CSV output: %v", err)
	}

	if len(records) != 3 {
		t.Fatalf("expected 3 CSV rows (header + 2 items), got %d", len(records))
	}

	wantHeader := []string{"name", "size", "unit", "category", "latest_price", "updated_at"}
	for i, h := range wantHeader {
		if records[0][i] != h {
			t.Errorf("header[%d] = %q, want %q", i, records[0][i], h)
		}
	}

	if records[1][0] != "Pipa PVC, Rucika" {
		t.Errorf("row 1 name = %q", records[1][0])
	}
	if records[1][1] != `3/4"` {
		t.Errorf("row 1 size = %q", records[1][1])
	}
	if records[1][4] != "45000" {
		t.Errorf("row 1 price = %q, want plain integer 45000", records[1][4])
	}
	if records[1][5] != "2026-12-11 14:30:00" {
		t.Errorf("row 1 updated_at = %q, want 2026-12-11 14:30:00", records[1][5])
	}
}
