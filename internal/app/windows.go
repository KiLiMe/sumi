package app

import (
	vapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	"github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/desktop"

	"sumi/internal/i18n"
	"sumi/internal/store"
)

// X11 may expose the window background before the compositor sees our first frame.
func (a *App) windowBackground() vapp.Color {
	c := a.theme.Background
	return vapp.Color{Red: float64(c.Red), Green: float64(c.Green), Blue: float64(c.Blue), Alpha: float64(c.Alpha)}
}

// Each tool has its own page and invalidator, but shares the application's
// window thread. A window being torn down must not close a newer instance.
type toolWindow struct {
	win     *vapp.Window
	invalid *vapp.Invalidator
	bounds  store.WindowBounds
	title   string
}

func (w *toolWindow) invalidate() {
	if w.win != nil {
		w.invalid.Invalidate()
	}
}

func (w *toolWindow) raise() {
	if w.win != nil {
		w.win.Show()
		w.invalidate()
	}
}

func (w *toolWindow) setTitle(title string) {
	if w.win != nil && w.title != title {
		w.title = title
		_ = w.win.SetTitle(title)
	}
}

func toolOrigin(b store.WindowBounds, monitors []vapp.Monitor) *gfx.Point {
	for _, m := range monitors {
		scale := max(m.Scale, 1)
		x, y := float32(b.X)*scale, float32(b.Y)*scale
		if x >= float32(m.X) && y >= float32(m.Y) && x+96*scale <= float32(m.X+m.Width) && y+48*scale <= float32(m.Y+m.Height) {
			return &gfx.Point{X: float32(b.X), Y: float32(b.Y)}
		}
	}
	return nil
}

func (w *toolWindow) configureGeometry(c *vapp.Config, main *vapp.Window) {
	saved, invalid := w.bounds, w.invalid
	// Wayland leaves placement to the compositor and only reports sizes.
	_, positioned := main.Frame()
	if saved.Width >= c.MinWidth && saved.Height >= c.MinHeight && saved.Width <= 8192 && saved.Height <= 8192 {
		if positioned {
			monitors, _ := main.Monitors()
			c.Origin = toolOrigin(saved, monitors)
		}
		if !positioned || c.Origin != nil {
			c.Width = saved.Width
			c.Height = saved.Height
		}
	}
	minWidth, minHeight := float32(c.MinWidth), float32(c.MinHeight)
	if !positioned {
		c.OnResize = func(size gfx.Size) {
			if w.invalid != invalid || size.Width < minWidth || size.Height < minHeight {
				return
			}
			if w.win != nil && (w.win.Maximized() || w.win.Fullscreen()) {
				return
			}
			w.bounds.Width, w.bounds.Height = int(size.Width), int(size.Height)
		}
	}
	c.OnFrameChange = func(f gfx.Rect) {
		if w.invalid == invalid && f.Width >= minWidth && f.Height >= minHeight {
			w.bounds = store.WindowBounds{X: int(f.X), Y: int(f.Y), Width: int(f.Width), Height: int(f.Height)}
		}
	}
}

func (a *App) openTool(w *toolWindow, saved store.WindowBounds, c vapp.Config, draw, closeTool func()) bool {
	if a.app == nil {
		return true
	}
	c.Class = "com.sumi.desktop"
	c.Icon = a.icon
	c.ClearColor = a.windowBackground()
	invalid := new(vapp.Invalidator)
	c.Invalidator = invalid
	*w = toolWindow{invalid: invalid, title: c.Title, bounds: saved}
	w.configureGeometry(&c, a.win)
	c.OnClosed = func() {
		if w.invalid == invalid {
			w.win = nil
			closeTool()
		}
	}
	win, err := desktop.OpenWindow(a.app, c, ui.PageConfig{Theme: &a.theme, View: func() {
		if w.invalid == invalid {
			draw()
		}
	}})
	if err != nil {
		*w = toolWindow{}
		a.sayError(err.Error())
		return false
	}
	w.win = win
	return true
}

func (a *App) dismiss(w *toolWindow, saved *store.WindowBounds) {
	win := w.win
	if b := w.bounds; b.Width > 0 && b != *saved {
		*saved = b
		a.stateDirty = true
	}
	if a.stateDirty {
		a.saveState()
	}
	*w = toolWindow{}
	if win != nil {
		win.Close()
	}
	if a.win != nil && !a.dialog.active && !a.closing {
		a.win.Show()
	}
}

func (a *App) closeTools() {
	a.closing = true
	a.closeCustomize()
	a.closeEncoding()
	a.closeSyntax()
	if a.fontDialog != nil {
		a.closeFont()
	}
	if a.findTarget != nil {
		a.FindClose()
	}
	if a.gotoWindow.win != nil {
		a.closeGotoDialog()
	}
}

func toolTitle(key string) string { return i18n.T(key) + " — " + i18n.T("appName") }
