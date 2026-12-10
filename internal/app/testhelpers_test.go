package app

import "sumi/internal/store"

// newTestApp is an app with the settings as given, and no window behind it.
func newTestApp(settings store.Settings) *App {
	a := newApp()
	a.settings = settings
	return a
}
