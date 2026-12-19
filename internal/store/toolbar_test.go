package store

import (
	"slices"
	"strings"
	"testing"
)

func TestToolbarConfig(t *testing.T) {
	d := Default()
	if !d.Toolbar.Visible || d.Toolbar.IconSize != 16 || d.Toolbar.ShowText {
		t.Fatal(d.Toolbar)
	}
	for _, src := range []string{"# keep\n", "[toolbar]\nbuttons = [\n 'openFile', # ]\n '|', 'copy', # ]\n] # keep\n", "[toolbar]\nbuttons = [] # keep\n"} {
		before, err := ParseConfig([]byte(src), d)
		if err != nil {
			t.Fatal(err)
		}
		after := before
		after.HideMenu, after.HideStatus, after.HideOccurrences = true, true, true
		after.Toolbar = Toolbar{IconSize: 24, ShowText: true, Buttons: []string{"copy", "|", "paste"}}
		patched, err := PatchConfig([]byte(src), before, after)
		if err != nil {
			t.Fatal(src, err)
		}
		if !strings.Contains(string(patched), "# keep") {
			t.Fatal(string(patched))
		}
		got, err := ParseConfig(patched, d)
		if err != nil || !got.HideMenu || !got.HideStatus || !got.HideOccurrences || got.Toolbar.Visible || !got.Toolbar.ShowText || got.Toolbar.IconSize != 24 || !slices.Equal(got.Toolbar.Buttons, after.Toolbar.Buttons) {
			t.Fatal(string(patched), err)
		}
	}
	if _, err := ParseConfig([]byte("[toolbar]\nicon_size=33"), d); err == nil {
		t.Fatal("accepted oversized icons")
	}
}

func TestToolbarEmptyButtons(t *testing.T) {
	before := Default()
	after := before
	after.Toolbar.Buttons = []string{}
	data, err := PatchConfig(nil, before, after)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseConfig(data, before)
	if err != nil || len(got.Toolbar.Buttons) != 0 {
		t.Fatal(string(data), got.Toolbar, err)
	}
}
