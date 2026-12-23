package languages

import (
	"strings"
	"testing"
)

func langName(l *Language) string {
	if l == nil {
		return ""
	}
	return l.Name
}

func TestForNotepad4NamesAndExtensions(t *testing.T) {
	for _, tc := range []struct{ file, want string }{
		{"a.go", "Go"},
		{"config.ini.in", "INI"},
		{"script.sh.in", "Shell"},
		{"my.cnf", "INI"},
		{"Kbuild", "Makefile"},
		{"Makefile.am", "Makefile"},
		{"Steepfile", "Ruby"},
		{"mozconfig", "Shell"},
		{"Kconfig", "INI"},
		{"Doxyfile", "INI"},
		{".bash_history", "Shell"},
		{".bash_logout", "Shell"},
		{".profile", "Shell"},
		{".htaccess", "INI"},
		{"README", "Markdown"},
	} {
		if got := langName(For(tc.file)); got != tc.want {
			t.Errorf("For(%q) = %q, want %q", tc.file, got, tc.want)
		}
	}
}

func TestForTextExtensionWins(t *testing.T) {
	if got := langName(ForText("a.go", `{"a": 1}`)); got != "Go" {
		t.Fatalf("extension should win over content, got %q", got)
	}
	if got := langName(ForText("a.ini", `{"a": 1}`)); got != "INI" {
		t.Fatalf("ini extension should win over content, got %q", got)
	}
}

func TestForTextMarkupSniff(t *testing.T) {
	for _, tc := range []struct{ text, want string }{
		{`<?xml version="1.0"?>`, "XML"},
		{`<?xml version="1.0"?><!DOCTYPE html>`, "HTML"},
		{"<!DOCTYPE html>\n<html></html>", "HTML"},
		{"<html><body></body></html>", "HTML"},
		{"<div></div>", "XML"},
		{"<!-- comment -->", "XML"},
		{"<?php echo 1;", "PHP"},
		{"\n\t <?xml version=\"1.0\"?>", "XML"},
	} {
		if got := langName(ForText("unknown", tc.text)); got != tc.want {
			t.Errorf("ForText(%q) = %q, want %q", tc.text, got, tc.want)
		}
	}
}

func TestForTextShebang(t *testing.T) {
	for _, tc := range []struct{ text, want string }{
		{"#!/usr/bin/python3\nprint(1)\n", "Python"},
		{"#!/usr/bin/env python3.12\nprint(1)\n", "Python"},
		{"#!/bin/bash\nif true; then :; fi\n", "Shell"},
		{"#!/usr/bin/env node\nconsole.log(1)\n", "JavaScript"},
		{"#!/usr/bin/scala\n", "Scala"},
		{"#!/usr/bin/Rscript\n", "R"},
		{"#!/usr/bin/php\n", "PHP"},
		{"#!/usr/bin/lua\n", "Lua"},
		{"#!/usr/bin/perl\nprint 1;\n", ""},
		{"#!/usr/bin/env -S python3\n", ""},
	} {
		if got := langName(ForText("unknown", tc.text)); got != tc.want {
			t.Errorf("ForText(%q) = %q, want %q", tc.text, got, tc.want)
		}
	}
}

func TestForTextModeLine(t *testing.T) {
	for _, tc := range []struct{ text, want string }{
		{"# -*- mode: python -*-\nx = 1\n", "Python"},
		{"// mode=ini\n[section]\nkey=value\n", "INI"},
		{"# vim: set mode: ruby\nputs 1\n", "Ruby"},
		{strings.Repeat("x", 600) + "\n# mode: python\n", "Python"},
	} {
		if got := langName(ForText("unknown", tc.text)); got != tc.want {
			t.Errorf("ForText(%q) = %q, want %q", tc.text, got, tc.want)
		}
	}
}

func TestForTextAutoDetect(t *testing.T) {
	for _, tc := range []struct{ name, text, want string }{
		{"yaml", "---\ntitle: x\n", "YAML"},
		{"yaml comment", "--- # doc\n", "YAML"},
		{"json object", "{\"a\": 1}\n", "JSON"},
		{"ini", "[section]\nkey=value\n", "INI"},
		{"cpp include", "#include <stdio.h>\nint main(void) { return 0; }\n", "C++"},
		{"cpp comment", "// note\nint x;\n", "C++"},
		{"shell words", "# note\nif true; then\nfi\n", "Shell"},
		{"config", "# note\nkey=value\n", "INI"},
		{"hash comment", "# note\n", "INI"},
		{"braces fallback", "{\nfoo\n}\n", "C++"},
		{"plain", "hello world\n", ""},
	} {
		if got := langName(ForText("unknown", tc.text)); got != tc.want {
			t.Errorf("%s: ForText(%q) = %q, want %q", tc.name, tc.text, got, tc.want)
		}
	}
}

func TestForTextDotFileAutoDetect(t *testing.T) {
	if got := langName(ForText(".unknown", "hello\n")); got != "INI" {
		t.Fatalf(".unknown dotfile = %q, want INI (Config in Notepad4)", got)
	}
	if got := langName(ForText("", "hello\n")); got != "" {
		t.Fatalf("untitled document = %q, want plain text", got)
	}
}

func TestForTextModeHeadWinsOverTail(t *testing.T) {
	head := "# mode: nosuch\n" + strings.Repeat("x\n", 400)
	tail := "# mode: python\n"
	text := head + tail
	if len(text) <= fileVarsBytes || len(text)-len(tail) <= fileVarsBytes {
		t.Fatal("test text must keep both chunks apart")
	}
	if got := sniffMode(text); got != nil {
		t.Fatalf("sniffMode = %q, want nil when head already named an unknown mode", got.Name)
	}
}

func TestForTextAmbiguousConfigSuffix(t *testing.T) {
	for _, tc := range []struct{ file, text, want string }{
		{"app.conf", "# comment\nkey=value\n", "INI"},
		{"app.conf", "[section]\nkey=value\n", "INI"},
		{"app.cfg", "<?xml version=\"1.0\"?>\n", "XML"},
		{"app.cfg", "---\nkey: value\n", "YAML"},
	} {
		if got := langName(ForText(tc.file, tc.text)); got != tc.want {
			t.Errorf("ForText(%q, %q) = %q, want %q", tc.file, tc.text, got, tc.want)
		}
	}
}

func TestForTextObjCAndMatlab(t *testing.T) {
	if got := langName(ForText("x.m", "#import <Foundation/Foundation.h>\n@interface X : NSObject\n@end\n")); got != "C++" {
		t.Fatalf("Objective-C .m = %q, want C++", got)
	}
	if got := langName(ForText("x.m", "function y = f(x)\n% comment\n")); got != "" {
		t.Fatalf("Matlab .m = %q, want plain text (no Matlab scheme)", got)
	}
	if got := langName(ForText("x.r", "REBOL []\n")); got != "" {
		t.Fatalf("Rebol .r = %q, want plain text (no Rebol scheme)", got)
	}
	if got := langName(ForText("x.r", "x <- 1\n")); got != "R" {
		t.Fatalf("R .r = %q, want R", got)
	}
}
