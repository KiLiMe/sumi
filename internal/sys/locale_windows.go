package sys

import (
	"golang.org/x/sys/windows"

	"sumi/locales"
)

// UserLocale is the desktop's preferred language as a BCP 47 tag, "" when
// Windows names none or none of them is a real language. Windows's own
// settings, not the POSIX environment variables, hold that choice.
func UserLocale() string {
	// The user's UI language list comes first, the system default second:
	// a user who only changed their display language still gets it.
	for _, preferred := range []func(uint32) ([]string, error){
		windows.GetUserPreferredUILanguages,
		windows.GetSystemPreferredUILanguages,
	} {
		tags, err := preferred(windows.MUI_LANGUAGE_NAME)
		if err != nil {
			continue
		}
		for _, tag := range tags {
			if tag = locales.Normalize(tag); tag != "" && tag != "posix" {
				return tag
			}
		}
	}
	return ""
}
