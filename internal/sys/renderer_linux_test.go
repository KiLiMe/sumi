package sys

import (
	"os"
	"testing"
)

func TestConfigureRenderer(t *testing.T) {
	for _, tc := range []struct {
		name           string
		session        string
		display        string
		waylandDisplay string
		waylandSocket  string
		gdkBackend     string
		renderer       string
		software       string
		want           string
	}{
		{name: "wayland session keeps hardware Vulkan", session: "wayland", display: ":0", waylandDisplay: "wayland-1"},
		{name: "wayland session type alone", session: "wayland", display: ":0"},
		{name: "x11 session with DISPLAY forces software", session: "x11", display: ":0", want: "1"},
		{name: "x11 session without DISPLAY falls through", session: "x11"},
		{name: "gdk backend x11 forces software", session: "wayland", display: ":0", waylandDisplay: "wayland-1", gdkBackend: "x11", want: "1"},
		{name: "gdk backend wayland first", display: ":0", gdkBackend: "wayland,x11"},
		{name: "x11 session takes precedence over gdk backend wayland", session: "x11", display: ":0", gdkBackend: "wayland", want: "1"},
		{name: "gdk backend x11 first overrides wayland session", session: "wayland", display: ":0", waylandDisplay: "wayland-1", gdkBackend: "x11,wayland", want: "1"},
		{name: "gdk backend empty uses session", session: "wayland", display: ":0", waylandDisplay: "wayland-1", gdkBackend: ""},
		{name: "gdk backend entries are trimmed", display: ":0", gdkBackend: " wayland , x11 "},
		{name: "gdk backend wildcard with wayland display", display: ":0", waylandDisplay: "wayland-1", gdkBackend: "*"},
		{name: "gdk backend wildcard without wayland display", display: ":0", gdkBackend: "*", want: "1"},
		{name: "no display at all", want: ""},
		{name: "display only is X11", display: ":0", want: "1"},
		{name: "wayland socket only", waylandSocket: "3"},
		{name: "explicit software 0 on x11 is kept", session: "x11", display: ":0", software: "0", want: "0"},
		{name: "explicit software 1 on wayland is kept", session: "wayland", display: ":0", waylandDisplay: "wayland-1", software: "1", want: "1"},
		{name: "explicit renderer on x11 is kept", session: "x11", display: ":0", renderer: "vulkan", want: ""},
		{name: "explicit renderer on display only is kept", display: ":0", renderer: "vulkan", want: ""},
		{name: "explicit renderer on wayland is kept", session: "wayland", display: ":0", waylandDisplay: "wayland-1", renderer: "vulkan", want: ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("XDG_SESSION_TYPE", tc.session)
			t.Setenv("DISPLAY", tc.display)
			t.Setenv("WAYLAND_DISPLAY", tc.waylandDisplay)
			t.Setenv("WAYLAND_SOCKET", tc.waylandSocket)
			t.Setenv("GDK_BACKEND", tc.gdkBackend)
			t.Setenv("VIVA_LINUX_RENDERER", tc.renderer)
			t.Setenv("VIVA_SOFTWARE_RENDERING", tc.software)
			if err := ConfigureRenderer(); err != nil {
				t.Fatal(err)
			}
			if got := os.Getenv("VIVA_SOFTWARE_RENDERING"); got != tc.want {
				t.Errorf("VIVA_SOFTWARE_RENDERING = %q, want %q", got, tc.want)
			}
		})
	}
}
