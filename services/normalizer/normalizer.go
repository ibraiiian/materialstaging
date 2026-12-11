package normalizer

import (
	"regexp"
	"strings"
)

var (
	multiSpaceRe   = regexp.MustCompile(`\s+`)
	dimSeparatorRe = regexp.MustCompile(`(\d)(?:\s+[xX×]\s*|\s*[xX×]\s+|\s*[X×]\s*)(\d)`)
	inchUnitRe     = regexp.MustCompile(`(?i)(\d)\s*(?:inch|inci|in)\b`)
	metricUnitRe   = regexp.MustCompile(`(?i)(\d)\s*(mm|cm|m|kg|gr|ml|l)\b`)
)

// ItemNormalized holds both clean display strings and lowercase deduplication keys.
type ItemNormalized struct {
	Name           string
	Size           string
	Unit           string
	NormalizedName string
	NormalizedSize string
	NormalizedUnit string
}

// NormalizeText trims surrounding whitespace and collapses consecutive spaces.
func NormalizeText(s string) string {
	return strings.TrimSpace(multiSpaceRe.ReplaceAllString(s, " "))
}

// NormalizeSize standardizes dimension separators (4X4 -> 4x4), inch units (3/4 in -> 3/4"),
// and common metric unit casing while preserving empty string for sizeless items.
func NormalizeSize(s string) string {
	cleaned := NormalizeText(s)
	if cleaned == "" {
		return ""
	}

	for {
		next := dimSeparatorRe.ReplaceAllString(cleaned, "${1}x${2}")
		if next == cleaned {
			break
		}
		cleaned = next
	}
	cleaned = inchUnitRe.ReplaceAllString(cleaned, `${1}"`)
	cleaned = metricUnitRe.ReplaceAllStringFunc(cleaned, func(match string) string {
		parts := metricUnitRe.FindStringSubmatch(match)
		if len(parts) != 3 {
			return strings.ToLower(match)
		}
		return parts[1] + strings.ToLower(parts[2])
	})

	return cleaned
}

// NormalizeUnit trims and lowercases unit labels while allowing empty string.
func NormalizeUnit(s string) string {
	return strings.ToLower(NormalizeText(s))
}

// NormalizeItem produces display-ready values and lowercase deduplication keys.
func NormalizeItem(name, size, unit string) ItemNormalized {
	cleanName := NormalizeText(name)
	cleanSize := NormalizeSize(size)
	cleanUnit := NormalizeUnit(unit)

	return ItemNormalized{
		Name:           cleanName,
		Size:           cleanSize,
		Unit:           cleanUnit,
		NormalizedName: strings.ToLower(cleanName),
		NormalizedSize: strings.ToLower(cleanSize),
		NormalizedUnit: cleanUnit,
	}
}
