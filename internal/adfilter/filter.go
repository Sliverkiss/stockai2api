package adfilter

import (
	"strings"

	cont "stockai2api/internal/const"
)

// IsAdContent checks full text for ad patterns (used for data-text)
func IsAdContent(text string) bool {
	if text == "" {
		return false
	}
	lower := strings.ToLower(text)
	for _, p := range cont.AdFilterPatterns {
		if strings.Contains(lower, strings.ToLower(p)) {
			return true
		}
	}
	return false
}

// IsAdDelta checks streaming delta for short ad patterns
func IsAdDelta(text string) bool {
	if text == "" {
		return false
	}
	lower := strings.ToLower(text)
	for _, p := range cont.AdShortPatterns {
		if strings.Contains(lower, strings.ToLower(p)) {
			return true
		}
	}
	return false
}

// AdState tracks ad filtering state machine
type AdState struct {
	Active bool
}

// Feed inputs a delta, returns true if it's an ad that should be filtered
func (s *AdState) Feed(text string) bool {
	if s.Active {
		return true // In ad mode, skip all
	}
	if IsAdDelta(text) {
		s.Active = true
		return true
	}
	return false
}

// Reset resets ad mode (called on text-end / finish events)
func (s *AdState) Reset() {
	s.Active = false
}
