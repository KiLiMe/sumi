package app

import (
	"math"

	"sumi/internal/store"
)

const zoomStep = 10

func (a *App) ZoomIn()    { a.SetZoom(a.current().zoomOf() + zoomStep) }
func (a *App) ZoomOut()   { a.SetZoom(a.current().zoomOf() - zoomStep) }
func (a *App) ResetZoom() { a.SetZoom(100) }

func (a *App) SetZoom(percent int) {
	t := a.current()
	if t == nil {
		return
	}
	percent = clampZoom(percent, a.settings.FontSize)
	if percent == t.zoomOf() {
		return
	}
	t.zoom = percent
	a.apply(t)
	a.redraw()
}

// clampZoom keeps the size a percent of base names within what the window can
// show, and gives back the percent that says that size.
func clampZoom(percent int, base float32) int {
	// Rounded outwards: the size itself is clamped where it is used, so the
	// ends of the range land on the smallest and the largest size exactly.
	lo := int(math.Floor(float64(store.MinFontSize) / float64(base) * 100))
	hi := int(math.Ceil(float64(store.MaxFontSize) / float64(base) * 100))
	return min(max(percent, lo), hi)
}

// zoomOf is the zoom of the tab as the status bar says it: the size of the
// settings is what it calls 100%.
func (t *tab) zoomOf() int {
	if t.zoom <= 0 {
		return 100
	}
	return t.zoom
}

// fontSize is the size the text of the tab is drawn at: the size of the
// settings, times the zoom of the tab, within what the window can show.
func (t *tab) fontSize(s store.Settings) float32 {
	size := s.FontSize * float32(t.zoomOf()) / 100
	return min(max(size, store.MinFontSize), store.MaxFontSize)
}
