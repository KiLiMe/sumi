//go:build !windows

package sys

import (
	"os"
	"strings"

	"sumi/locales"
)

// UserLocale is the desktop's preferred language as a BCP 47 tag, "" when
// the environment names none that is a real language. Unix desktops publish
// that choice in the POSIX locale variables.
func UserLocale() string {
	for _, name := range []string{"LANGUAGE", "LC_ALL", "LC_MESSAGES", "LANG"} {
		value := os.Getenv(name)
		if value == "" {
			continue
		}
		// LANGUAGE may hold a colon-separated preference list.
		for _, tag := range strings.Split(value, ":") {
			if tag = locales.Normalize(tag); tag != "" && tag != "posix" {
				return tag
			}
		}
	}
	return ""
}
