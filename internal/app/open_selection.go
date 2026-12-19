package app

import (
	"net/url"
	"path/filepath"
	"strings"
	"unicode"

	"sumi/internal/i18n"
	"sumi/internal/sys"
)

func (a *App) openSelection() {
	t := a.current()
	if t == nil || t.loading || t.doc == nil {
		return
	}
	value := strings.TrimSpace(selectedText(t.doc, t.doc.Selection()))
	if len(value) >= 2 && (value[0] == '"' || value[0] == '\'' || value[0] == '`') && value[len(value)-1] == value[0] {
		value = value[1 : len(value)-1]
	}
	if value == "" {
		return
	}
	if strings.IndexFunc(value, unicode.IsControl) >= 0 || strings.HasPrefix(value, "//") || strings.HasPrefix(value, `\\`) {
		a.sayError(i18n.T("invalidSelectionTarget"))
		return
	}
	// Drive letters are local paths, even though URL parsers see a scheme.
	prefix, _, hasColon := strings.Cut(value, ":")
	if filepath.VolumeName(value) == "" && hasColon && !strings.ContainsAny(prefix, `/\`) {
		u, err := url.Parse(value)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || strings.Contains(value, `\`) || strings.IndexFunc(value, unicode.IsSpace) >= 0 {
			a.sayError(i18n.T("invalidSelectionTarget"))
			return
		}
		if err := openExternalURL(u.String()); err != nil {
			a.sayError(err.Error())
		}
		return
	}
	if !filepath.IsAbs(value) && t.path != "" {
		value = filepath.Join(filepath.Dir(t.path), value)
	}
	path, err := filepath.Abs(value)
	if err != nil {
		a.sayError(err.Error())
		return
	}
	info, err := sys.Inspect(path)
	if err == nil && info.IsDir() {
		a.revealSide()
		a.showSide(path)
		return
	}
	a.openInspected(path, info, err, openOptions{})
}
