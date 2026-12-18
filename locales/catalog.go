// Package locales holds the translated messages of the window: one JSON file
// per language, en.json being the source. The files are compiled into the
// program, and the catalog is the one place that says which languages exist.
package locales

import (
	"embed"
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"
)

//go:embed *.json
var files embed.FS

// Catalog holds the messages of en and every translation beside it.
type Store struct {
	source   string
	messages map[string]map[string]string
	langs    []string
}

// Catalog is the application's catalog, filled from the embedded files.
var Catalog = load()

func load() *Store {
	c := &Store{source: "en", messages: map[string]map[string]string{}}
	entries, err := files.ReadDir(".")
	if err != nil {
		panic(err)
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		tag := strings.TrimSuffix(e.Name(), ".json")
		data, err := files.ReadFile(e.Name())
		if err != nil {
			panic(err)
		}
		m := map[string]string{}
		if err := json.Unmarshal(data, &m); err != nil {
			panic(fmt.Sprintf("locales: %s: %v", e.Name(), err))
		}
		c.messages[tag] = m
		if tag != c.source {
			c.langs = append(c.langs, tag)
		}
	}
	slices.Sort(c.langs)
	c.langs = append([]string{c.source}, c.langs...)
	return c
}

// Languages are the languages the catalog holds, the source first.
func (c *Store) Languages() []string { return slices.Clone(c.langs) }

// Message is one entry of a catalog.
type Message struct{ Text string }

// Message returns the message of key that the catalog holds, the language it
// was found in, and whether it was found.
func (c *Store) Message(locale, key string) (*Message, string, bool) {
	lang := c.match(locale)
	if m, ok := c.messages[lang][key]; ok {
		return &Message{Text: m}, lang, true
	}
	if m, ok := c.messages[c.source][key]; ok {
		return &Message{Text: m}, c.source, true
	}
	return nil, "", false
}

var placeholder = regexp.MustCompile(`\{([A-Za-z0-9_]+)\}`)

// Format says the message of key in locale with the placeholders of args
// filled in. A key that no catalog holds comes back as itself.
func (c *Store) Format(locale, key string, args map[string]any) string {
	lang := c.match(locale)
	text, ok := c.messages[lang][key]
	if !ok {
		text, ok = c.messages[c.source][key]
		if !ok {
			return key
		}
	}
	if len(args) == 0 || !strings.ContainsRune(text, '{') {
		return text
	}
	return placeholder.ReplaceAllStringFunc(text, func(s string) string {
		name := s[1 : len(s)-1]
		v, ok := args[name]
		if !ok {
			return s
		}
		return fmt.Sprint(v)
	})
}

// match returns the catalog language that best suits locale. An unknown or
// empty tag gives the source language, and a Chinese tag of any region gives
// zh-Hans, the one Chinese translation the catalog holds.
func (c *Store) match(locale string) string {
	tag := normalize(locale)
	if tag == "" {
		return c.source
	}
	if _, ok := c.messages[tag]; ok {
		return tag
	}
	base := tag
	if i := strings.IndexByte(base, '-'); i >= 0 {
		base = base[:i]
	}
	if strings.EqualFold(base, "zh") {
		for _, l := range c.langs {
			if strings.HasPrefix(strings.ToLower(l), "zh") {
				return l
			}
		}
	}
	for _, l := range c.langs {
		if strings.EqualFold(l, base) {
			return l
		}
	}
	if strings.EqualFold(base, "en") {
		return c.source
	}
	return c.source
}

// Normalize returns the BCP 47 spelling of locale as far as it can tell, ""
// for a tag that is not one. POSIX forms such as zh_CN.UTF-8 are accepted.
func Normalize(locale string) string { return normalize(locale) }

func normalize(locale string) string {
	s := strings.TrimSpace(locale)
	if i := strings.IndexAny(s, ".@"); i >= 0 {
		s = s[:i]
	}
	s = strings.ReplaceAll(s, "_", "-")
	s = strings.Trim(s, "-")
	parts := strings.Split(s, "-")
	if len(parts) < 1 || len(parts[0]) < 2 || len(parts[0]) > 3 {
		return ""
	}
	for i, p := range parts {
		if p == "" {
			return ""
		}
		if i == 0 {
			for _, r := range p {
				if !((r >= 'a' && r <= 'z') || (r >= 'A' && r <= 'Z')) {
					return ""
				}
			}
			parts[i] = strings.ToLower(p)
			continue
		}
		parts[i] = title(p)
	}
	return strings.Join(parts, "-")
}

func title(s string) string {
	if len(s) == 1 {
		return strings.ToUpper(s)
	}
	// Region subtags are upper case, script subtags title case, and the rest
	// lower case, as BCP 47 spells them.
	if len(s) == 2 || len(s) == 3 || (len(s) == 4 && !isScript(s)) {
		return strings.ToUpper(s)
	}
	return strings.ToUpper(s[:1]) + strings.ToLower(s[1:])
}

func isScript(s string) bool {
	for _, r := range s {
		if !(r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z') {
			return false
		}
	}
	return true
}

var _ = path.Base
