package sys

import (
	"os"
	"testing"
)

func TestConfigureRenderer(t *testing.T) {
	for _, tc := range []struct{ renderer, software, want string }{{"", "", "1"}, {"vulkan", "", ""}, {"", "0", "0"}, {"vulkan", "1", "1"}} {
		t.Setenv("VIVA_LINUX_RENDERER", tc.renderer)
		t.Setenv("VIVA_SOFTWARE_RENDERING", tc.software)
		if err := ConfigureRenderer(); err != nil {
			t.Fatal(err)
		}
		if got := os.Getenv("VIVA_SOFTWARE_RENDERING"); got != tc.want {
			t.Errorf("renderer %q software %q: got %q, want %q", tc.renderer, tc.software, got, tc.want)
		}
	}
}
