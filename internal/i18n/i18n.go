// Package i18n names the messages the window says. The words live in
// ../locales, a file per language, and this package is the way the packages
// that may not import them say a message by the key it is filed under.
package i18n

import (
	"sync/atomic"

	"sumi/internal/sys"
	"sumi/locales"
)

// chosen is the language the settings picked, "" for the system's.
var chosen atomic.Value

// SetLocale sets the language the window speaks, "" for the system's.
func SetLocale(tag string) {
	if tag != "" {
		tag = locales.Normalize(tag)
	}
	chosen.Store(tag)
}

// Locale is the language the window is in, as a BCP 47 tag.
func Locale() string {
	if tag, _ := chosen.Load().(string); tag != "" {
		return tag
	}
	return systemLocale()
}

// systemLocale is the desktop's preferred language, "en" when the system
// names none the catalogs can use.
func systemLocale() string {
	if tag := sys.UserLocale(); tag != "" {
		return tag
	}
	return "en"
}

// T is the message of key in the language the window is in. A key no
// catalog has comes back as itself: a missing message reads as its key
// rather than as nothing.
func T(key string) string { return locales.Catalog.Format(Locale(), key, nil) }

// F is the message of key with the placeholders of args filled in.
func F(key string, args map[string]any) string { return locales.Catalog.Format(Locale(), key, args) }

// Languages are the languages the catalogs are translated to.
func Languages() []string { return locales.Catalog.Languages() }
