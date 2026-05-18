package installer

import (
	"testing"
	"unicode/utf8"
)

// Length bounds for pedagogy strings. The didactic panel rendered by
// `ulk install` is ~80 columns wide and wraps each field over ~2 lines.
// J3/J5 surfaces must use these same constants when sizing the panel.
const (
	maxPedagogyWhy     = 120
	maxPedagogyUnlocks = 90
	maxPedagogyWithout = 120
)

// TestPedagogyCompleteness is the anti-drift lock: every module in All must
// carry a non-empty Why. A new module added without pedagogy fails the CI.
func TestPedagogyCompleteness(t *testing.T) {
	for _, m := range All {
		if m.Pedagogy().Why == "" {
			t.Errorf("module %q has an empty Pedagogy().Why — every module must explain why it matters", m.Key())
		}
	}
}

// TestPedagogyLengthBounds keeps the didactic strings short enough to render
// in the ~80-column install panel without overflowing.
func TestPedagogyLengthBounds(t *testing.T) {
	for _, m := range All {
		p := m.Pedagogy()
		if n := utf8.RuneCountInString(p.Why); n > maxPedagogyWhy {
			t.Errorf("module %q: Pedagogy().Why is %d chars, max %d", m.Key(), n, maxPedagogyWhy)
		}
		if n := utf8.RuneCountInString(p.Unlocks); n > maxPedagogyUnlocks {
			t.Errorf("module %q: Pedagogy().Unlocks is %d chars, max %d", m.Key(), n, maxPedagogyUnlocks)
		}
		if n := utf8.RuneCountInString(p.Without); n > maxPedagogyWithout {
			t.Errorf("module %q: Pedagogy().Without is %d chars, max %d", m.Key(), n, maxPedagogyWithout)
		}
	}
}
