// Package tools contains text conversions independent of editor state.
package tools

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"html"
	"math/big"
	"net/url"
	"strings"
	"sync"
	"unicode/utf8"

	"github.com/longbridgeapp/opencc"
	"golang.org/x/text/width"
)

var invalid = errors.New("unsupported tool input")
var simplified = sync.OnceValues(func() (*opencc.OpenCC, error) { return opencc.New("t2s") })
var traditional = sync.OnceValues(func() (*opencc.OpenCC, error) { return opencc.New("s2t") })

func Convert(id, s string) (string, error) {
	switch id {
	case "base64Encode":
		return base64.StdEncoding.EncodeToString([]byte(s)), nil
	case "base64Decode":
		b, err := base64.StdEncoding.DecodeString(strings.TrimSpace(s))
		if err != nil || !utf8.Valid(b) {
			return "", invalid
		}
		return string(b), nil
	case "urlEncode":
		return strings.ReplaceAll(url.QueryEscape(s), "+", "%20"), nil
	case "urlDecode":
		v, err := url.QueryUnescape(s)
		if err != nil || !utf8.ValidString(v) {
			return "", invalid
		}
		return v, nil
	case "htmlEscape":
		return html.EscapeString(s), nil
	case "htmlUnescape":
		return html.UnescapeString(s), nil
	case "toFullWidth":
		return width.Widen.String(s), nil
	case "toHalfWidth":
		return width.Narrow.String(s), nil
	case "toSimplified", "toTraditional":
		load := simplified
		if id == "toTraditional" {
			load = traditional
		}
		cc, err := load()
		if err != nil {
			return "", err
		}
		return cc.Convert(s)
	case "jsonFormat", "jsonCompact":
		return formatJSON(s, id == "jsonFormat")
	case "calculateExpression":
		return calculate(strings.TrimSpace(s))
	case "toBinary", "toOctal", "toDecimal", "toHex":
		return number(strings.TrimSpace(s), id)
	}
	return "", invalid
}

func number(s, id string) (string, error) {
	if len(s) > 4096 {
		return "", invalid
	}
	base := 10
	u := strings.ToLower(strings.TrimLeft(s, "+-"))
	if strings.HasPrefix(u, "0x") || strings.HasPrefix(u, "0b") || strings.HasPrefix(u, "0o") {
		base = 0
	}
	n, ok := new(big.Int).SetString(s, base)
	if !ok {
		return "", invalid
	}
	switch id {
	case "toBinary":
		return n.Text(2), nil
	case "toOctal":
		return n.Text(8), nil
	case "toHex":
		return strings.ToUpper(n.Text(16)), nil
	}
	return n.String(), nil
}

func formatJSON(s string, indent bool) (string, error) {
	var b bytes.Buffer
	if err := json.Compact(&b, []byte(s)); err != nil {
		return "", err
	}
	if !indent {
		return b.String(), nil
	}
	// Bound indentation expansion before allocating the formatted output.
	depth, extra := 0, 0
	quoted, escape := false, false
	for _, c := range b.Bytes() {
		if quoted {
			if !escape && c == '"' {
				quoted = false
			}
			escape = !escape && c == '\\'
			continue
		}
		switch c {
		case '"':
			quoted = true
		case '[', '{':
			depth++
			extra += 2 * depth
		case ']', '}':
			depth--
			extra += 2 * depth
		case ',':
			extra += 2 * depth
		}
		if extra > 16<<20 {
			return "", invalid
		}
	}
	var out bytes.Buffer
	if err := json.Indent(&out, b.Bytes(), "", "  "); err != nil {
		return "", err
	}
	return out.String(), nil
}
