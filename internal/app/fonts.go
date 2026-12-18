package app

import (
	"fmt"
	"slices"
	"strconv"
	"strings"

	vapp "github.com/vivaui/viva/app"

	"sumi/internal/i18n"
	"sumi/internal/store"
	uiw "sumi/internal/ui"
)

// Fontconfig may measure every installed family. Only the font dialog
// needs the list, and it can show the current choice while the scan runs.
type fontList struct {
	ready chan struct{}
	names []string
}

func (f *fontList) load(list func() []string, invalid *vapp.Invalidator) {
	if f.ready != nil {
		// Reopening before discovery finishes creates a different invalidator.
		if invalid != nil {
			select {
			case <-f.ready:
			default:
				go func() { <-f.ready; invalid.Invalidate() }()
			}
		}
		return
	}
	f.ready = make(chan struct{})
	go func() {
		names := slices.Clone(list())
		slices.SortFunc(names, func(a, b string) int { return strings.Compare(strings.ToLower(a), strings.ToLower(b)) })
		f.names = names
		close(f.ready)
		if invalid != nil {
			invalid.Invalidate()
		}
	}()
}

func (f *fontList) available() []string {
	select {
	case <-f.ready:
		return f.names
	default:
		return nil
	}
}

// fontFamilyChoices are the values the font family line steps through: the
// system's monospaced font as "", then the installed ones. A family the
// settings keep but the machine no longer has stays in the list.
func (a *App) fontFamilyChoices() ([]string, []string) {
	s := a.settings
	raw := []string{""}
	labels := []string{i18n.T("settingSystemMonospace")}
	for _, name := range a.fonts.available() {
		raw = append(raw, name)
		labels = append(labels, name)
	}
	if s.FontFamily != "" && !slices.Contains(raw, s.FontFamily) {
		raw = append(raw, s.FontFamily)
		labels = append(labels, s.FontFamily)
	}
	return raw, labels
}

func (a *App) openFont() {
	if a.fontDialog != nil {
		a.fontWindow.raise()
		return
	}
	a.fontDialog = &uiw.FontDialog{Family: a.settings.FontFamily, Size: fmt.Sprint(a.settings.FontSize)}
	config := vapp.Config{Title: toolTitle("settingFontFamily"), Width: 440, Height: 246, MinWidth: 380, MinHeight: 240}
	if !a.openTool(&a.fontWindow, a.settings.SettingsWindow, config, a.fontPage, a.closeFont) {
		a.fontDialog = nil
		return
	}
	a.fonts.load(vapp.MonospaceFamilies, a.fontWindow.invalid)
}

func (a *App) closeFont() {
	if a.fontDialog == nil {
		return
	}
	a.fontDialog = nil
	a.dismiss(&a.fontWindow, &a.settings.SettingsWindow)
	a.restoreEditorFocus()
	a.redraw()
}

func (a *App) fontPage() {
	if a.fontDialog == nil {
		return
	}
	if a.dialog.active {
		uiw.ToolWaiting(false)
		return
	}
	a.fontWindow.setTitle(toolTitle("settingFontFamily"))
	names, labels := a.fontFamilyChoices()
	size, valid := a.fontSizeInput()
	a.fontDialog.Draw(names, labels, size, valid, a.fonts.available() == nil, a)
}

func (a *App) fontSizeInput() (float32, bool) {
	n, err := strconv.ParseFloat(strings.TrimSpace(a.fontDialog.Size), 32)
	if err != nil || !(n >= store.MinFontSize && n <= store.MaxFontSize) {
		return a.settings.FontSize, false
	}
	return float32(n), true
}

func (a *App) applyFont() {
	if a.fontDialog == nil {
		return
	}
	size, ok := a.fontSizeInput()
	if !ok {
		return
	}
	next := a.settings
	next.FontFamily = a.fontDialog.Family
	next.FontSize = size
	if a.commitPreferences(next) {
		a.closeFont()
	}
}
