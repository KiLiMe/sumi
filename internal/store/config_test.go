package store

import (
	"strings"
	"testing"
)

func TestConfigRoundTrip(t *testing.T) {
	s := Default()
	s.Search.CloseAfter = true
	s.Language = "zh-Hans"
	s.FontFamily = "A # 字体"
	data, err := ConfigText(s)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseConfig(data, Default())
	if err != nil || !Equal(s, got) {
		t.Fatal(got, err)
	}
}

func TestPatchConfig(t *testing.T) {
	for _, src := range []string{"# test\r\n[editor] # ok\r\n wrap  = false  # mine\r\n", "[editor]", "editor.wrap=false # mine\n", "editor = { wrap = false } # mine\n", ""} {
		before := Default()
		after := before
		after.Wrap = true
		after.FontSize = 17
		out, err := PatchConfig([]byte(src), before, after)
		if err != nil {
			t.Fatal(src, err)
		}
		if strings.Contains(src, "# mine") && !strings.Contains(string(out), "# mine") {
			t.Fatal(string(out))
		}
	}
}

func TestConfigRejectsInvalidInput(t *testing.T) {
	s := Default()
	s.Wrap = true
	for _, src := range []string{"[editor]\nwrap = 12", "font.size=nan", "appearance.theme='other'", "[bad"} {
		got, err := ParseConfig([]byte(src), s)
		if err == nil || !Equal(got, s) {
			t.Fatal(src, got, err)
		}
	}
}
