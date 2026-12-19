package store

import (
	"bytes"
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/pelletier/go-toml/v2/unstable"
)

// Keep token ranges only. Parser nodes are invalidated by NextExpression.
type span struct{ start, end int }
type configLayout struct {
	values map[string]span
	insert map[string]int
}

func pathOf(n *unstable.Node) string {
	var keys []string
	for it := n.Key(); it.Next(); {
		keys = append(keys, strings.ReplaceAll(string(it.Node().Data), ".", "\x00"))
	}
	return strings.Join(keys, ".")
}

func stringArraySpan(data []byte, n *unstable.Node) span {
	v := n.Value()
	// The parser supplies raw ranges for strings but not the enclosing array.
	var offset int
	for it := n.Key(); it.Next(); {
		r := it.Node().Raw
		offset = int(r.Offset + r.Length)
	}
	start := offset + bytes.IndexByte(data[offset:], '[')
	offset = start + 1
	for it := v.Children(); it.Next(); {
		r := it.Node().Raw
		offset = int(r.Offset + r.Length)
	}
	for offset < len(data) && data[offset] != ']' {
		if data[offset] == '#' {
			for offset < len(data) && data[offset] != '\n' {
				offset++
			}
		} else {
			offset++
		}
	}
	return span{start, min(len(data), offset+1)}
}

func layout(data []byte) (configLayout, error) {
	l := configLayout{make(map[string]span), make(map[string]int)}
	var parser unstable.Parser
	parser.Reset(data)
	section := ""
	var field func(string, *unstable.Node)
	field = func(prefix string, n *unstable.Node) {
		key := prefix + pathOf(n)
		v := n.Value()
		if v.Kind == unstable.InlineTable {
			for it := v.Children(); it.Next(); {
				if it.Node().Kind == unstable.KeyValue {
					field(key+".", it.Node())
				}
			}
			return
		}
		if key == "toolbar.buttons" && v.Kind == unstable.Array {
			l.values[key] = stringArraySpan(data, n)
			return
		}
		l.values[key] = span{int(v.Raw.Offset), int(v.Raw.Offset + v.Raw.Length)}
	}
	for parser.NextExpression() {
		n := parser.Expression()
		switch n.Kind {
		case unstable.ArrayTable:
			section = pathOf(n) + "."
		case unstable.Table:
			section = pathOf(n) + "."
			offset := int(n.Child().Raw.Offset)
			end := bytes.IndexByte(data[offset:], '\n')
			if end < 0 {
				l.insert[section] = len(data)
			} else {
				l.insert[section] = offset + end + 1
			}
		case unstable.KeyValue:
			field(section, n)
		}
	}
	return l, parser.Error()
}

// PatchConfig compares canonical values, then edits only the changed values
// in the user's source. Missing keys go into their table or above all tables.
func PatchConfig(data []byte, before, after Settings) ([]byte, error) {
	original, err := layout(data)
	if err != nil {
		return nil, err
	}
	old, err := ConfigText(before)
	if err != nil {
		return nil, err
	}
	prev, err := layout(old)
	if err != nil {
		return nil, err
	}
	fresh, err := ConfigText(after)
	if err != nil {
		return nil, err
	}
	next, err := layout(fresh)
	if err != nil {
		return nil, err
	}
	type edit struct {
		span
		value string
	}
	var edits []edit
	newline := "\n"
	if bytes.Contains(data, []byte("\r\n")) {
		newline = "\r\n"
	}
	for key, r := range next.values {
		prior := prev.values[key]
		value := string(fresh[r.start:r.end])
		if value == string(old[prior.start:prior.end]) {
			continue
		}
		target, ok := original.values[key]
		if !ok {
			section, name, _ := strings.Cut(key, ".")
			at, exists := original.insert[section+"."]
			if !exists {
				name = key
				at = len(data) - len(bytes.TrimPrefix(data, []byte("\xef\xbb\xbf")))
			}
			target = span{at, at}
			value = name + " = " + value + newline
			if at > 0 && data[at-1] != '\n' {
				value = newline + value
			}
		}
		edits = append(edits, edit{target, value})
	}
	slices.SortFunc(edits, func(a, b edit) int {
		if a.start != b.start {
			return a.start - b.start
		}
		return strings.Compare(a.value, b.value)
	})
	var out bytes.Buffer
	pos := 0
	for _, e := range edits {
		out.Write(data[pos:e.start])
		out.WriteString(e.value)
		pos = e.end
	}
	out.Write(data[pos:])
	// Never commit a patch that changed the meaning of an unrelated field.
	got, err := ParseConfig(out.Bytes(), after)
	if err != nil {
		return nil, err
	}
	if !reflect.DeepEqual(preferences(got), preferences(after)) {
		return nil, fmt.Errorf("sumi.toml: unable to preserve configuration")
	}
	return out.Bytes(), nil
}
