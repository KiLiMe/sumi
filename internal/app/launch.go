package app

import (
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/egoist/mygo"
)

func (a *App) listenForFiles() {
	// mygo emits OnOpenFile again for registered extensions after OnSecondInstance.
	// Ignore those echoes so mixed batches keep their order and prompt only once.
	var forwarded []string
	mygo.App.OnSecondInstance(func(args []string, dir string) {
		a.win.Restore()
		a.win.Focus()
		forwarded = a.openLaunch(args, dir)
		a.win.Update(func() { forwarded = nil })
	})
	mygo.App.OnOpenFile(func(path string) {
		for _, p := range forwarded {
			if samePath(p, path) {
				return
			}
		}
		a.open(path)
	})
}

func (a *App) openArgs() bool {
	return len(a.openLaunch(os.Args[1:], "")) > 0
}

// A relative argument belongs to the launching process, not the running editor.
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
		if !filepath.IsAbs(arg) && dir != "" {
			arg = filepath.Join(dir, arg)
		}
		paths = append(paths, arg)
		a.open(arg)
	}
	return paths
}
