package app

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"sumi/internal/store"
)

// Keep partial input such as "1." out of the live settings until the user
// submits it. The step buttons and reset use the same bound field.
type numberField struct {
	read  func(store.Settings) string
	write func(*store.Settings, string) bool
	step  func(*store.Settings, int)
	hint  string
}

func numeric[T int | float32](by, lo, hi float64, field func(*store.Settings) *T) *numberField {
	return &numberField{
		step: func(s *store.Settings, dir int) {
			v := field(s)
			next := math.Round((float64(*v)+by*float64(dir))*10) / 10
			*v = T(min(hi, max(lo, next)))
		},
		hint: fmt.Sprintf("%g–%g", lo, hi),
		read: func(s store.Settings) string { return fmt.Sprint(*field(&s)) },
		write: func(s *store.Settings, raw string) bool {
			n, err := strconv.ParseFloat(strings.TrimSpace(raw), 64)
			if err != nil || math.IsNaN(n) || n < lo || n > hi {
				return false
			}
			if _, integer := any(*field(s)).(int); integer && math.Trunc(n) != n {
				return false
			}
			*field(s) = T(n)
			return true
		},
	}
}

func (a *App) applySettingsInputs() {
	next := a.settings
	for _, p := range prefs {
		if input := a.numberInputs[p.name]; input != nil && !p.number.write(&next, *input) {
			a.settingsQuery = p.name
			a.redraw()
			return
		}
	}
	before := a.settings
	a.settingsOpen = false
	if !store.Equal(before, next) {
		a.settings = next
		a.settingsChanged(before)
	}
	a.redraw()
}
