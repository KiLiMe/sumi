// The dependency rules, checked mechanically so that a package cannot
// quietly grow an import its layer does not allow.
package app_test

import (
	"os/exec"
	"strings"
	"testing"
)

// pure is what a package that runs without a machine may not import: the OS
// itself, and the layers above it, which a pure package must not call back
// into. internal/sys is the one place that touches the disk, and internal/app
// is the only package that reads the settings and hands them down.
var pure = []string{"os", "os/exec", "path/filepath", "sumi/internal/sys", "sumi/internal/app", "sumi/internal/ui"}

// rules says what each package must not import.
var rules = map[string][]string{
	"sumi/internal/action":    pure,
	"sumi/internal/codec":     pure,
	"sumi/internal/draft":     pure,
	"sumi/internal/fault":     pure,
	"sumi/internal/i18n":      pure,
	"sumi/internal/languages": pure,
	"sumi/internal/palette":   pure,
	"sumi/internal/session":   pure,
	"sumi/internal/store":     pure,
	"sumi/internal/symbols":   pure,
	"sumi/internal/ui":        pure,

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
