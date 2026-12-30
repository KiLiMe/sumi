// Command desktopfile writes the installed Linux menu entry from viva.toml.
// Metadata and translations come from Viva's manifest and desktopentry
// packages; only the install-specific paths and window class are supplied here.
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/vivaui/viva/tools/desktopentry"
	"github.com/vivaui/viva/tools/manifest"
	"github.com/vivaui/viva/tools/mimeinfo"
)

func main() {
	dir := flag.String("C", ".", "directory holding viva.toml")
	program := flag.String("program", "", "installed program path")
	launcher := flag.String("launcher", "", "optional launcher command placed before the program")
	icon := flag.String("icon", "", "installed icon path")
	wmclass := flag.String("wmclass", "", "StartupWMClass value")
	flag.Parse()
	if *program == "" {
		fatal("missing -program")
	}
	data, err := desktopFile(*dir, *program, *launcher, *icon, *wmclass)
	if err != nil {
		fatal(err.Error())
	}
	if _, err := os.Stdout.Write(data); err != nil {
		fatal(err.Error())
	}
}

func desktopFile(dir, program, launcher, icon, wmclass string) ([]byte, error) {
	loaded, err := manifest.Load(dir)
	if err != nil {
		return nil, err
	}
	if !loaded.Found {
		return nil, fmt.Errorf("desktopfile: %s has no viva.toml", dir)
	}
	var types []mimeinfo.Type
	for _, kind := range loaded.App.FileTypes {
		if len(kind.Extensions) == 0 || !kind.EnabledOn("linux") {
			continue
		}
		types = append(types, mimeinfo.Type{MIME: kind.MIME, Name: kind.Name, Extensions: kind.Extensions})
	}
	exec := desktopentry.QuoteExec(program)
	if launcher = strings.TrimSpace(launcher); launcher != "" {
		exec = launcher + " " + exec
	}
	entry := desktopentry.Entry{
		Name:           loaded.App.Name,
		Comment:        loaded.Linux.Comment,
		Exec:           exec,
		Icon:           icon,
		Categories:     []string{loaded.Linux.LinuxCategory(), "TextEditor"},
		Keywords:       loaded.Linux.Keywords,
		Locales:        loaded.Linux.Locales,
		StartupWMClass: wmclass,
		URLSchemes:     loaded.App.URLSchemes,
		MimeTypes:      mimeinfo.Types(types),
	}
	return entry.Bytes()
}

func fatal(message string) {
	fmt.Fprintln(os.Stderr, "desktopfile: "+message)
	os.Exit(1)
}
