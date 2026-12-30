package journal

import (
	"strings"
	"unicode"
)

// Adapted from Beacon's hidden-text detection (Asymptote Labs, MIT,
// see BEACON-LICENSE). Refuse all variation selectors here, including
// emoji presentation. Never silently normalize the bytes under review.
// This is a decision and retrieval guard, not a new storage schema.
func visibleReview(fields ...string) bool {
	for _, field := range fields {
		if strings.IndexFunc(field, func(r rune) bool {
			return r == '\u2800' || unicode.In(r, unicode.Other_Default_Ignorable_Code_Point, unicode.Variation_Selector)
		}) >= 0 {
			return false
		}
	}
	return true
}
