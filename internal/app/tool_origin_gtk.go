//go:build linux && vivagtk

package app

// A GTK/X11 origin triggers a second move after the window manager adds decorations.
const restoreToolOrigin = false
