package folding

import (
	"slices"
	"testing"
)

func TestJSONFolding(t *testing.T) {
	for _, tc := range []struct {
		name   string
		value  string
		ranges []Range
	}{
		{
			name:   "object and array on separate lines",
			value:  "{\n  \"a\": [1, 2],\n  \"b\": 3\n}\n",
			ranges: []Range{{0, 3}},
		},
		{
			name:   "nested objects",
			value:  "{\n  \"a\": {\n    \"b\": 1\n  }\n}\n",
			ranges: []Range{{0, 4}, {1, 3}},
		},
		{
			name:   "single line object",
			value:  "{\"a\": [1,2]}\n",
			ranges: nil,
		},
		{
			name:   "block comment folds",
			value:  "{\n  /* note\n     more */\n  \"a\": 1\n}\n",
			ranges: []Range{{0, 4}, {1, 2}},
		},
		{
			name:   "top level block comment",
			value:  "/*\nx\n*/\n",
			ranges: []Range{{0, 2}},
		},
		{
			name:   "braces in strings and comments",
			value:  "{\n  \"s\": \"} {\", // }\n  /* } */\n  \"b\": 2\n}\n",
			ranges: []Range{{0, 4}},
		},
		{
			name:   "single quoted string",
			value:  "{\n  's': '}',\n}\n",
			ranges: []Range{{0, 2}},
		},
		{
			name:   "closing brace beyond base",
			value:  "}\n{\n\"a\": 1\n}\n",
			ranges: []Range{{1, 3}},
		},
		{
			name:   "line continuation keeps a string open",
			value:  "{\n  \"s\": \"a\\\nb\",\n  \"c\": 2\n}\n",
			ranges: []Range{{0, 4}},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := Compute(tc.value, "JSON")
			if !slices.Equal(got.Ranges, tc.ranges) {
				t.Fatalf("ranges %+v, want %+v (lines %+v)", got.Ranges, tc.ranges, got.Lines)
			}
		})
	}
}

func TestJSONFoldLevels(t *testing.T) {
	got := Compute("{\n  \"a\": {\n    \"b\": 1\n  }\n}\n", "JSON")
	want := []Line{
		{Level: 0, Header: true},
		{Level: 1, Header: true},
		{Level: 2},
		{Level: 2},
		{Level: 1},
		{Level: 0},
	}
	if !slices.Equal(got.Lines, want) {
		t.Fatalf("lines %+v, want %+v", got.Lines, want)
	}
}

func TestINIFolding(t *testing.T) {
	for _, tc := range []struct {
		name   string
		value  string
		ranges []Range
	}{
		{"empty", "", nil},
		{"section without trailing newline", "[one]\nx=y", []Range{{0, 1}}},
		{"section includes trailing empty line", "[one]\nx=y\n", []Range{{0, 2}}},
		{"empty sections", "[one]\n[two]\n", []Range{{1, 2}}},
		{"trailing whitespace", "[one]\nx=y\n\n \t\r\n", []Range{{0, 4}}},
		{"between sections", "[one]\nx=y\n\n[two]\nz=w\n", []Range{{0, 2}, {3, 5}}},
		{"crlf unicode", " \t[中文]\r\nx=y\r\n[末]\r\nz=w\r\n", []Range{{0, 1}, {2, 4}}},
		{"comment block before section", "; c1\n; c2\n[sec]\nx=y\n", []Range{{0, 1}, {2, 4}}},
		{"single comment before section", "; c1\n[sec]\nx=y\n", []Range{{1, 3}}},
		{"comment block inside section", "[s]\n; c1\n; c2\nx=y\n", []Range{{0, 4}, {1, 2}}},
		{"inline comment is not a comment line", "[s]\nkey=1 ; c\n; c2\n[t]\n", []Range{{0, 2}, {3, 4}}},
		{"empty section first", "[one]\n[two]\nx=y\n", []Range{{1, 3}}},
		{"comments at eof", "; a\n; b\n", []Range{{0, 1}}},
		{"section with comment at eof", "[s]\n; c1\n; c2\n", []Range{{0, 3}}},
		{"comment-only section before next section", "[Settings2]\n;UILanguage=\n;SingleInstance=1\n[Recent Files]\n", []Range{{0, 2}, {3, 4}}},
		{"comment-only section after blank", "[s]\n\n; c1\n; c2\n", []Range{{0, 4}}},
		{"comment block after key keeps fold", "[s]\nkey=1\n; c1\n; c2\n", []Range{{0, 4}, {2, 3}}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			for _, language := range []string{"INI", "properties", "iNi"} {
				got := Compute(tc.value, language)
				if !slices.Equal(got.Ranges, tc.ranges) {
					t.Fatalf("language %q ranges %+v, want %+v (lines %+v)", language, got.Ranges, tc.ranges, got.Lines)
				}
			}
		})
	}
}

func TestINIFoldLevels(t *testing.T) {
	got := Compute("[s]\n; c1\n; c2\nx=y\n", "INI")
	want := []Line{
		{Level: 0, Header: true},
		{Level: 1, Header: true},
		{Level: 2},
		{Level: 1},
		{Level: 1},
	}
	if !slices.Equal(got.Lines, want) {
		t.Fatalf("lines %+v, want %+v", got.Lines, want)
	}
}

func TestINISuppressesDuplicateCommentFold(t *testing.T) {
	got := Compute("[Settings2]\n;UILanguage=\n;SingleInstance=1\n[Recent Files]\n", "INI")
	want := []Line{
		{Level: 0, Header: true},
		{Level: 1},
		{Level: 1},
		{Level: 0, Header: true},
		{Level: 1},
	}
	if !slices.Equal(got.Lines, want) {
		t.Fatalf("lines %+v, want %+v", got.Lines, want)
	}
}

func TestIndentFolding(t *testing.T) {
	value := "outer {\n  inner:\n    print(\"}\") // }\n\n  next\n}\nroot:\n\tchild\n\n"
	want := []Range{{0, 5}, {1, 2}, {6, 7}}
	got := Compute(value, "Go")
	if !slices.Equal(got.Ranges, want) {
		t.Fatalf("ranges %+v, want %+v", got.Ranges, want)
	}
	if !got.Lines[0].Header || got.Lines[0].Level != 0 || !got.Lines[1].Header || got.Lines[1].Level != 1 {
		t.Fatalf("unexpected levels %+v", got.Lines[:3])
	}
}

func TestIndentFoldingLimit(t *testing.T) {
	var b []byte
	for i := 0; i < 9000; i++ {
		b = append(b, "{\n  x\n}\n"...)
	}
	got := Compute(string(b), "Go")
	if len(got.Ranges) != 0 {
		t.Fatalf("expected no ranges past the limit, got %d", len(got.Ranges))
	}
}
