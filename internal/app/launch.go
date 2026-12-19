package app

import (
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	vapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/app/singleinstance"

	"sumi/internal/i18n"
	"sumi/internal/sys"
)

// claimInstance keeps the application to one running copy per user. A later
// launch hands its arguments to the running copy and exits.
func (a *App) claimInstance() (claim *singleinstance.Instance, primary bool) {
	if a.independent {
		return nil, true
	}
	claim, primary, err := singleinstance.SingleInstance("com.sumi.desktop", os.Args[1:], func(launch singleinstance.Launch) {
		a.receiveLaunch(launch.Args)
	})
	if err != nil {
		return nil, true
	}
	return claim, primary
}

// receiveLaunch queues the arguments of another launch and wakes the window
// when it is already running.
func (a *App) receiveLaunch(args []string) {
	a.launchMu.Lock()
	a.launchArgs = append(a.launchArgs, args...)
	delivery := a.delivery
	a.launchMu.Unlock()
	if delivery != nil {
		delivery.Post(func() {
			if a.win != nil {
				if !a.win.Maximized() {
					a.win.Show()
				}
			}
			a.drainLaunch()
		})
	}
}

// drainLaunch opens the files another launch handed over.
func (a *App) drainLaunch() {
	if args := a.takeLaunch(); len(args) > 0 {
		a.openLaunch(args)
		a.redraw()
	}
}

// takeLaunch takes the arguments another launch handed over.
func (a *App) takeLaunch() []string {
	a.launchMu.Lock()
	defer a.launchMu.Unlock()
	args := a.launchArgs
	a.launchArgs = nil
	return args
}

// openLaunch opens the files of a command line, resolving relative paths
// against the directory of the running process. It reports whether the
// command line named any file at all.
func (a *App) openLaunch(args []string) bool {
	opened := false
	for _, arg := range args {
		if arg == "" {
			continue
		}
		if u, err := url.Parse(arg); err == nil && u.Scheme == "file" {
			if u.Path == "" || (u.Host != "" && !strings.EqualFold(u.Host, "localhost")) {
				continue
			}
			arg = filepath.FromSlash(u.Path)
			if runtime.GOOS == "windows" {
				arg = strings.TrimPrefix(arg, `\`)
			}
		}
		if !filepath.IsAbs(arg) {
			if abs, err := filepath.Abs(arg); err == nil {
				arg = abs
			}
		}
		opened = true
		a.open(arg)
	}
	return opened
}

// setDelivery gives receiveLaunch the way to the window thread.
func (a *App) setDelivery(d *vapp.Delivery) {
	a.launchMu.Lock()
	a.delivery = d
	a.launchMu.Unlock()
}

const independentFlag = "--sumi-independent"

func independentLaunch(args []string) bool {
	return (len(args) == 1 || len(args) == 2 && filepath.IsAbs(args[1])) && args[0] == independentFlag
}

var startWindowProcess = sys.StartSelf

func (a *App) openNewWindow() {
	t := a.current()
	if t == nil || t.path == "" {
		return
	}
	path, err := filepath.Abs(t.path)
	if err != nil {
		a.sayError(err.Error())
		return
	}
	info, err := sys.Inspect(path)
	if err != nil || !info.Mode().IsRegular() {
		a.sayError(i18n.F("openFailed", map[string]any{"path": path}))
		return
	}
	if err := startWindowProcess(independentFlag, path); err != nil {
		a.sayError(err.Error())
	}
}
