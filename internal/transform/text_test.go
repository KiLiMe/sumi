package transform

import "testing"

func TestTabs(t *testing.T) {
	const expanded = "  a   b\n中  c   d "
	const tabs = "\ta\tb\n中\tc\td "
	if got := Tabs(tabs, "中", 4, true); got != expanded {
		t.Errorf("expand %q", got)
	}
	if got := Tabs(expanded, "中", 4, false); got != tabs {
		t.Errorf("compress %q", got)
	}
}

func TestCase(t *testing.T) {
	for id, want := range map[string]string{
		"upperCase":    "HELLO WORLD。ÇA",
		"lowerCase":    "hello world。ça",
		"invertCase":   "HeLLO wORLD。Ça",
		"titleCase":    "Hello World。Ça",
		"sentenceCase": "Hello world。Ça",
	} {
		if got := ChangeCase("hEllo World。çA", id); got != want {
			t.Errorf("%s: %q", id, got)
		}
	}
}
