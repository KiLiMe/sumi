// Package app is the editor's state and what its actions do: the tabs, the
// settings, the menu, and the file work behind them. internal/ui draws what
// this package holds; the OS is reached through internal/sys only.
package app

import (
	"fmt"
	"image/png"
	"log"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"sync"
	"time"

	vapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/gfx"
	vui "github.com/vivaui/viva/ui"
	"github.com/vivaui/viva/ui/desktop"
	"github.com/vivaui/viva/window"

	"sumi/internal/codec"
	"sumi/internal/draft"
	"sumi/internal/fault"
	"sumi/internal/i18n"
	"sumi/internal/store"
	"sumi/internal/sys"
	uiw "sumi/internal/ui"
)

// version is the application's version, as the About dialog names it. The
// release build keeps it in step with viva.toml.
var version = "0.1.0"

// App is the window's state, kept across frames.
type App struct {
	win      *vapp.Window
	app      *vapp.Application
	invalid  *vapp.Invalidator
	delivery *vapp.Delivery

	// view holds what the drawing side keeps across frames.
	view  uiw.Model
	theme gfx.Theme

	windowDoc    string
	windowEdited bool

	settings     store.Settings
	lastSettings store.Settings
	settingsOpen bool
	settingsFile string
	fonts        fontList

	tabs    []*tab
	active  int
	visit   uint64
	nextKey int
	// closedPaths are the files recently closed, newest last, for Reopen.
	closedPaths []string
	// message is what the window says, "" for nothing.
	message string

	// side is the file tree beside the editor, and sideSplit the divider
	// that gives it its width.
	side           sidePane
	sideSplit      uiw.SplitterState
	sideWidthDirty bool

	// pending are the files waiting to be read and reading says one is on the
	// way: a batch of large files costs one text in memory at a time.
	pending []pendingRead
	reading bool

	// autoSaveTimer is the timer of the periodic save, nil while it is off.
	autoSaveTimer *time.Timer

	// palette is the command palette over the window.
	palette paletteState

	// drafts is the index of the recovery copies of unsaved text, and
	// draftsTimer the one timer that looks at that text again between frames.
	drafts          draft.Index
	draftsTimer     *time.Timer
	draftIndexRetry time.Time

	// dialog is the question over the window, and dialogCancel is what a
	// dismissal by Escape or the scrim does.
	dialog       dialogState
	allowClose   func()
	allowClosing bool

	// focusToken changes when the editor should take the keyboard.
	focusToken int

	// hadFind says the find dialog was open in the previous frame, so a close
	// the modal made on its own is noticed and the keyboard goes back.
	hadFind bool

	// closing says a close request is waiting for its answer.
	closing bool
	// hadSettings remembers the settings page was in front last frame, so
	// closing it gives the keyboard back to the editor.
	hadSettings bool

	// launchMu guards launchArgs, queued by another process's launch before
	// the window thread is ready to open them.
	launchMu   sync.Mutex
	launchArgs []string
}

// loadWindowIcon reads the bundled icon, or the portable installation copy.
func loadWindowIcon() (vapp.WindowIcon, error) {
	candidates := []string{}
	if exe, err := os.Executable(); err == nil {
		candidates = append(candidates, filepath.Join(filepath.Dir(exe), "icon.png"), filepath.Join(filepath.Dir(exe), "..", "resources", "icon.png"))
	}
	for _, path := range candidates {
		f, err := os.Open(path)
		if err != nil {
			continue
		}
		img, decodeErr := png.Decode(f)
		_ = f.Close()
		if decodeErr != nil {
			return vapp.WindowIcon{}, decodeErr
		}
		b := img.Bounds()
		if b.Dx() != b.Dy() {
			return vapp.WindowIcon{}, fmt.Errorf("window icon must be square")
		}
		rgba := make([]byte, b.Dx()*b.Dy()*4)
		for y := 0; y < b.Dy(); y++ {
			for x := 0; x < b.Dx(); x++ {
				r, g, bl, a := img.At(b.Min.X+x, b.Min.Y+y).RGBA()
				i := (y*b.Dx() + x) * 4
				rgba[i], rgba[i+1], rgba[i+2], rgba[i+3] = byte(r>>8), byte(g>>8), byte(bl>>8), byte(a>>8)
			}
		}
		return vapp.WindowIcon{Size: b.Dx(), RGBA: rgba}, nil
	}
	return vapp.WindowIcon{}, fmt.Errorf("icon.png not found")
}

// Run starts the editor and blocks until its window closes.
func Run() {
	// Under XWayland the GTK shell's X11 backend is the one that receives
	// pointer, keyboard and input-method events reliably; an explicit choice
	// in the environment is kept.
	if runtime.GOOS == "linux" && os.Getenv("GDK_BACKEND") == "" && os.Getenv("DISPLAY") != "" {
		os.Setenv("GDK_BACKEND", "x11")
	}
	a := newApp()
	a.loadSettings()
	if a.settings.Language != "" {
		i18n.SetLocale(a.settings.Language)
	}
	// One window per user: a later launch hands its files to the running copy
	// and leaves.
	claim, primary := a.claimInstance()
	if !primary {
		return
	}
	if claim != nil {
		defer claim.Close()
	}
	a.invalid = new(vapp.Invalidator)
	a.theme = uiw.Theme(a.settings.Theme, false)
	err := vapp.RunApplication(func(application *vapp.Application) error {
		a.app = application
		a.setDelivery(application.Delivery())
		icon, iconErr := loadWindowIcon()
		if iconErr != nil {
			log.Printf("load window icon: %v", iconErr)
		}
		win, err := desktop.OpenWindow(application, vapp.Config{
			Title:       i18n.T("appName"),
			Class:       "com.sumi.desktop",
			Icon:        icon,
			Width:       1100,
			Height:      760,
			MinWidth:    520,
			MinHeight:   320,
			Invalidator: a.invalid,
			OnCloseRequest: func(allow func()) {
				a.requestClose(allow)
			},
			// A file another program wrote while the window was in the
			// background is looked at again when it comes back to the front.
			OnActivate: func() {
				a.post(a.CheckDisk)
			},
			OnPointer: a.view.MenuPointer,
		}, vui.PageConfig{View: a.page, Theme: &a.theme})
		if err != nil {
			return err
		}
		a.win = win
		a.start()
		return nil
	})
	if err != nil {
		log.Print(fault.Line(fault.WindowStart, err.Error()))
	}
}

func (a *App) start() {
	if a.app != nil {
		a.app.OnOpenFile(func(path string) {
			a.post(func() {
				a.open(path)
				a.redraw()
			})
		})
	}
	if path, err := sys.SettingsFile(); err == nil {
		a.settingsFile = path
	}
	// The files the command line names, then the last session's tabs.
	opened := a.openLaunch(os.Args[1:])
	// A second launch may have handed files over while the window was being
	// made.
	if args := a.takeLaunch(); len(args) > 0 && a.openLaunch(args) {
		opened = true
	}
	if !opened && !a.restoreLastSession() {
		a.NewFile()
	}
	// The text the last window did not save comes back after the tabs it
	// belongs to.
	a.loadDrafts()
	a.restoreDrafts()
	a.armAutoSave()
	a.takeFocus()
	a.redraw()
}

// page declares the window for one frame.
func (a *App) page() {
	a.reconcileDialog()
	a.reconcileFind()
	a.reconcileSettings()
	if a.hadSettings && !a.settingsOpen {
		a.restoreEditorFocus()
	}
	a.hadSettings = a.settingsOpen
	if a.palette.wasOpen && !a.palette.open {
		a.clearPalette()
		a.restoreEditorFocus()
	}
	a.palette.wasOpen = a.palette.open
	a.reconcilePalette()
	a.syncWindowTitle()
	s := a.state()
	a.theme = uiw.Theme(s.Theme, a.systemDark())
	a.view.Draw(s, a)
}

// state is what the view draws this frame.
func (a *App) state() uiw.State {
	a.countStats()
	a.trackSideWidth()
	if a.win != nil {
		a.trackDrafts()
	}
	tabs := make([]uiw.Tab, len(a.tabs))
	for i, t := range a.tabs {
		if t.find.Sync(t.doc) {
			t.view.Code.Reveal(t.doc.ByteOffset(t.doc.Caret()))
		}
		tabs[i] = uiw.Tab{
			Key:            t.key,
			Title:          t.title,
			Path:           t.path,
			Modified:       t.modified(),
			Doc:            t.doc,
			View:           t.view,
			Surface:        t.surface,
			ReadOnly:       t.readOnly,
			Wrap:           a.settings.Wrap,
			LineNumbers:    a.settings.LineNumbers,
			ShowWhitespace: a.settings.ShowWhitespace,
			FontFamily:     a.settings.FontFamily,
			FontSize:       t.fontSize(a.settings),
			TabSize:        a.settings.TabSize,
			Language:       t.lang,
			Unlit:          t.unlit,
			Encoding:       string(t.enc),
			Ending:         t.ending,
			Zoom:           t.zoomOf(),
			Loading:        t.loading,
			Stats:          t.stats,
			Find:           &t.find,
		}
	}
	if t := a.current(); t != nil && t.find.Open {
		a.storeFindOptions(t)
	}
	if len(tabs) > 1 {
		distinguishTabs(tabs)
	}
	lang, enc := "", string(codec.UTF8)
	if t := a.current(); t != nil {
		lang, enc = t.lang, string(t.enc)
	}
	paletteItems, paletteSelected, paletteEmpty, paletteHint := a.palettePage()
	var dlg *uiw.Dialog
	if a.dialog.active {
		d := &uiw.Dialog{Title: a.dialog.title, Message: a.dialog.message}
		for _, b := range a.dialog.buttons {
			d.Buttons = append(d.Buttons, uiw.DialogButton{Label: b.label, Primary: b.primary, Danger: b.danger})
		}
		dlg = d
	}
	return uiw.State{
		Enabled:         a.enabled,
		Tabs:            tabs,
		Active:          a.active,
		Message:         a.message,
		Encodings:       encodingNames,
		Theme:           a.settings.Theme,
		Dark:            a.systemDark(),
		Checked:         a.checked,
		ActiveLanguage:  lang,
		ActiveEncoding:  enc,
		SettingsOpen:    &a.settingsOpen,
		SettingsRows:    a.settingRows(),
		SettingsFile:    a.settingsFile,
		Dialog:          dlg,
		DialogOpen:      &a.dialog.open,
		PaletteOpen:     &a.palette.open,
		PaletteQuery:    &a.palette.query,
		PaletteItems:    paletteItems,
		PaletteSelected: paletteSelected,
		PaletteEmpty:    paletteEmpty,
		PaletteHint:     paletteHint,
		Side:            a.sideState(),
		FocusToken:      a.focusToken,
		FindHistory:     a.settings.SearchFindHistory,
		ReplaceHistory:  a.settings.SearchReplaceHistory,
		Version:         version,
	}
}

func (a *App) systemDark() bool {
	switch a.settings.Theme {
	case "dark":
		return true
	case "light":
		return false
	}
	return vapp.SystemAppearance() == window.AppearanceDark
}

// say shows line in the status bar until the next message, and logs it: a
// line that went by too fast, or that a crash took away, is still there to
// read afterwards.
func (a *App) say(line string) {
	log.Print(line)
	a.message = line
	a.redraw()
}

// redraw asks the window for a frame.
func (a *App) redraw() {
	if a.invalid != nil {
		a.invalid.Invalidate()
	}
}

// post runs fn on the window thread: directly when there is no delivery
// (tests), through the application's delivery in a running window, which
// also repaints.
func (a *App) post(fn func()) {
	if a.delivery != nil && a.delivery.Post(fn) {
		return
	}
	fn()
}

// NewFile opens an empty tab.
func (a *App) NewFile() {
	base := i18n.T("untitled")
	used := make(map[string]bool, len(a.tabs))
	for _, t := range a.tabs {
		used[t.title] = true
	}
	name := base
	for n := 2; used[name]; n++ {
		name = base + " " + strconv.Itoa(n)
	}
	a.tabs = append(a.tabs, a.newTab("", name, codec.Decoded{}))
	a.activate(len(a.tabs) - 1)
	a.message = ""
	a.takeFocus()
	a.redraw()
}

// Close asks the window to close, as the Quit item and the window's close
// button do: both ask about unsaved work.
func (a *App) Close() {
	if a.win != nil {
		a.win.Close()
		return
	}
	a.requestClose(func() {})
}

// finishClose writes the session and keeps what the window leaves behind.
func (a *App) finishClose() {
	a.saveLastSession()
	a.clearDrafts()
	if a.sideWidthDirty {
		a.saveSettings()
	}
}

// takeFocus asks the editor of the tab in front to take the keyboard.
func (a *App) takeFocus() {
	a.focusToken++
}

// newKey names a tab across frames.
func (a *App) newKey() string {
	a.nextKey++
	return "tab-" + strconv.Itoa(a.nextKey)
}

// syncWindowTitle names the document in the window title, and marks it when
// the text differs from the file.
func (a *App) syncWindowTitle() {
	if a.win == nil {
		return
	}
	name, edited := "", false
	if t := a.current(); t != nil {
		name, edited = t.title, t.modified()
	}
	if name != a.windowDoc || edited != a.windowEdited {
		title := i18n.T("appName")
		if name != "" {
			title = name + " — " + title
		}
		if edited {
			title = "• " + title
		}
		_ = a.win.SetTitle(title)
		a.windowDoc, a.windowEdited = name, edited
	}
}
