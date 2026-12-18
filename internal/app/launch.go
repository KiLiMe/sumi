package app

import (
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	vapp "github.com/vivaui/viva/app"
	"github.com/vivaui/viva/app/singleinstance"
)

// claimInstance keeps the application to one running copy per user. A later
// launch hands its arguments to the running copy and exits.
func (a *App) claimInstance() (claim *singleinstance.Instance, primary bool) {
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
	a.launchMu.Lock()
	args, dir := a.launchArgs, a.launchDir
	a.launchArgs, a.launchDir = nil, ""
	a.launchMu.Unlock()
	if len(args) > 0 {
		a.openLaunch(args, dir)
		a.refresh()
	}
}

// openLaunch opens the files of a command line, resolving relative paths
// against the directory of the launching process.
func (a *App) openLaunch(args []string, dir string) []string {
	paths := make([]string, 0, len(args))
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
			if dir != "" {
				arg = filepath.Join(dir, arg)
			} else if abs, err := filepath.Abs(arg); err == nil {
				arg = abs
			}
		}
		paths = append(paths, arg)
		a.open(arg)
	}
	return paths
}

// setDelivery gives receiveLaunch the way to the window thread.
func (a *App) setDelivery(d *vapp.Delivery) {
	a.launchMu.Lock()
	a.delivery = d
	a.launchMu.Unlock()
}
