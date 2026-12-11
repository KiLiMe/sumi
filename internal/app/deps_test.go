// The dependency rules, checked mechanically so that a package cannot
// quietly grow an import its layer does not allow.
package app_test

import (
	"os/exec"
	"strings"
	"testing"
)

// rules says what each package must not import. The pure packages — the
// ones the tests run without a machine — stay clear of the OS: internal/sys
// is the one place that touches it, and internal/app is the only package
// that reads the settings and hands them down.
var rules = map[string][]string{
	"sumi/internal/action":    {"os", "os/exec", "path/filepath", "sumi/internal/sys", "sumi/internal/app", "sumi/internal/ui"},
	"sumi/internal/codec":     {"os", "os/exec", "path/filepath", "sumi/internal/sys", "sumi/internal/app", "sumi/internal/ui"},
	"sumi/internal/fault":     {"os", "os/exec", "path/filepath", "sumi/internal/app"},
	"sumi/internal/palette":   {"os", "os/exec", "path/filepath", "sumi/internal/sys", "sumi/internal/app", "sumi/internal/ui"},
	"sumi/internal/session":   {"os", "os/exec", "path/filepath", "sumi/internal/sys", "sumi/internal/app"},
	"sumi/internal/store":     {"os", "os/exec", "path/filepath", "sumi/internal/sys", "sumi/internal/app"},
	"sumi/internal/symbols":   {"os", "os/exec", "path/filepath", "sumi/internal/sys", "sumi/internal/app", "sumi/internal/ui"},
	"sumi/internal/ui":        {"os", "os/exec", "path/filepath", "sumi/internal/sys", "sumi/internal/app"},
	"sumi/internal/i18n":      {"os", "os/exec", "path/filepath", "sumi/internal/sys", "sumi/internal/app", "sumi/internal/ui"},
	"sumi/internal/languages": {"os", "os/exec", "path/filepath", "sumi/internal/sys", "sumi/internal/app", "sumi/internal/ui"},

	// internal/sys is the only package that may reach the OS, but not the
	// packages above it.
	"sumi/internal/sys": {"sumi/internal/app", "sumi/internal/ui"},
}

// TestImports checks the rules through go list, so the check reads the
// imports Go resolves rather than the ones spelled in the files.
func TestImports(t *testing.T) {
	for pkg, banned := range rules {
		out, err := exec.Command("go", "list", "-f", `{{join .Imports "\n"}}`, pkg).Output()
		if err != nil {
			t.Fatalf("go list %s: %v", pkg, err)
		}
		imports := strings.Fields(string(out))
		for _, bad := range banned {
			for _, got := range imports {
				if got == bad {
					t.Errorf("%s imports %s, which its layer does not allow", pkg, bad)
				}
			}
		}
	}
}
