package app

import (
	"math"

	"sumi/internal/store"
)

// zoomStep is how far one press of a zoom key moves the text, in percent: the
// four steps the status bar offers are wider than a key pressed on its own.
const zoomStep = 10

// ZoomIn, ZoomOut and ResetZoom give the text of the tab in front a larger,
// smaller, or the settings' size. The zoom is that tab's own (ADR-025):
// enlarging one file's text does not enlarge the next one's, and it is not a
// setting, so nothing is written.
func (a *App) ZoomIn()  { a.zoomBy(zoomStep) }
func (a *App) ZoomOut() { a.zoomBy(-zoomStep) }
func (a *App) ResetZoom() {
	a.setZoom(a.current(), 100)
}

// SetZoom gives the text of the tab in front the size the percent names, as the
// status bar offers it.
func (a *App) SetZoom(percent int) { a.setZoom(a.current(), percent) }

func (a *App) zoomBy(step int) {
	t := a.current()
	if t == nil {
		return
	}
	a.setZoom(t, t.zoomOf()+step)
}

// setZoom gives the tab the zoom, within what the window can show: a percent
// past the largest size would have the bar name a size the text does not have.
func (a *App) setZoom(t *tab, percent int) {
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
