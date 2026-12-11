package categorizer

import (
	"slices"
	"strings"
)

const DefaultCategory = "Lain-lain"

// Categories lists all official building-store product categories.
var Categories = []string{
	"Pipa & Fitting",
	"Semen & Material Dasar",
	"Besi & Baja",
	"Cat & Pelapis",
	"Paku, Baut & Mur",
	"Kelistrikan",
	"Kayu & Triplek",
	"Alat Pertukangan",
	DefaultCategory,
}

type categoryRule struct {
	category string
	keywords []string
}

var rules = []categoryRule{
	{
		category: "Alat Pertukangan",
		keywords: []string{"palu", "gergaji", "obeng", "tang", "meteran", "bor", "gerinda", "cangkul", "sendok semen"},
	},
	{
		category: "Pipa & Fitting",
		keywords: []string{"pipa", "pvc", "rucika", "elbow", "knee", "tee", "sok", "valve", "kran"},
	},
	{
		category: "Semen & Material Dasar",
		keywords: []string{"semen", "pasir", "batu", "bata", "hebel", "mortar", "gresik", "tiga roda", "holcim"},
	},
	{
		category: "Besi & Baja",
		keywords: []string{"besi", "baja", "holo", "hollow", "kanal", "siku", "wiremesh", "beton", "cnp", "spandek", "bondek"},
	},
	{
		category: "Cat & Pelapis",
		keywords: []string{"cat", "dulux", "nippon", "avitex", "aquaproof", "no drop", "vernis", "thinner", "kuas", "rol"},
	},
	{
		category: "Paku, Baut & Mur",
		keywords: []string{"paku", "baut", "mur", "sekrup", "skrup", "fisher", "dynabolt", "angkur", "ring"},
	},
	{
		category: "Kelistrikan",
		keywords: []string{"kabel", "saklar", "stop kontak", "mcb", "lampu", "fitting", "pipa conduit", "broco"},
	},
	{
		category: "Kayu & Triplek",
		keywords: []string{"kayu", "kaso", "reng", "balok", "triplek", "multiplek", "papan", "mdf", "hpl"},
	},
}

// Detect determines the product category from its name using case-insensitive keyword matching.
func Detect(name string) string {
	lower := strings.ToLower(strings.TrimSpace(name))
	if lower == "" {
		return DefaultCategory
	}

	// Check "pipa conduit" before generic "pipa" so electrical conduit maps to Kelistrikan.
	if strings.Contains(lower, "pipa conduit") {
		return "Kelistrikan"
	}

	for _, r := range rules {
		for _, kw := range r.keywords {
			if strings.Contains(lower, kw) {
				return r.category
			}
		}
	}

	return DefaultCategory
}

// IsValid reports whether category is one of the official categories.
func IsValid(category string) bool {
	return slices.Contains(Categories, category)
}
