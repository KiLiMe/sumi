package codec

import (
	"cmp"
	"slices"
	"strings"

	"golang.org/x/text/encoding"
	"golang.org/x/text/encoding/charmap"
	"golang.org/x/text/encoding/japanese"
	"golang.org/x/text/encoding/korean"
	"golang.org/x/text/encoding/simplifiedchinese"
	"golang.org/x/text/encoding/traditionalchinese"
	textunicode "golang.org/x/text/encoding/unicode"
)

// Keep the original UTF-16 identifiers for existing sessions and drafts.
const (
	UTF16LERaw Encoding = "UTF-16 LE (no BOM)"
	UTF16BERaw Encoding = "UTF-16 BE (no BOM)"
	GBK        Encoding = "GBK"
)

type format struct {
	name           Encoding
	group, aliases string
	codec          encoding.Encoding
}

var formats = []format{
	{UTF8, "Unicode", "65001", nil},
	{UTF8BOM, "Unicode", "65001 bom", nil},
	{UTF16LE, "Unicode", "1200 utf16lebom", nil},
	{UTF16BE, "Unicode", "1201 utf16bebom", nil},
	{UTF16LERaw, "Unicode", "1200", textunicode.UTF16(textunicode.LittleEndian, textunicode.IgnoreBOM)},
	{UTF16BERaw, "Unicode", "1201", textunicode.UTF16(textunicode.BigEndian, textunicode.IgnoreBOM)},
	{GB18030, "Chinese", "54936", simplifiedchinese.GB18030},
	{GBK, "Chinese", "936 cp936", simplifiedchinese.GBK},
	{"Big5", "Chinese", "950 cp950", traditionalchinese.Big5},
	{"Shift_JIS", "Japanese", "932 sjis cp932", japanese.ShiftJIS},
	{"EUC-JP", "Japanese", "51932", japanese.EUCJP},
	{"ISO-2022-JP", "Japanese", "50220", japanese.ISO2022JP},
	{"EUC-KR", "Korean", "949 cp949 51949", korean.EUCKR},
	{"Windows-1252", "Western", "1252 cp1252", charmap.Windows1252},
	{"ISO-8859-1", "Western", "28591 latin1", charmap.ISO8859_1},
	{"ISO-8859-15", "Western", "28605 latin9", charmap.ISO8859_15},
	{"IBM 437", "Western", "437 cp437", charmap.CodePage437},
	{"IBM 850", "Western", "850 cp850", charmap.CodePage850},
	{"Macintosh", "Western", "10000 macroman", charmap.Macintosh},
	{"Windows-1250", "Central", "1250 cp1250", charmap.Windows1250},
	{"ISO-8859-2", "Central", "28592 latin2", charmap.ISO8859_2},
	{"Windows-1251", "Cyrillic", "1251 cp1251", charmap.Windows1251},
	{"KOI8-R", "Cyrillic", "20866", charmap.KOI8R},
	{"KOI8-U", "Cyrillic", "21866", charmap.KOI8U},
	{"IBM 866", "Cyrillic", "866 cp866", charmap.CodePage866},
}

func lookup(enc Encoding) *format {
	for i := range formats {
		if formats[i].name == enc {
			return &formats[i]
		}
	}
	return nil
}

func Named(name string) (Encoding, bool) { e := Encoding(name); return e, lookup(e) != nil }
func (e Encoding) Label() string {
	if e == UTF16LE || e == UTF16BE {
		return string(e) + " BOM"
	}
	return string(e)
}

type Group struct {
	Key   string
	Names []string
}

func Groups(uses map[string]int) []Group {
	common := []string{string(UTF8), string(UTF8BOM), string(GB18030), string(GBK)}
	var groups []Group
	for _, f := range formats {
		name := string(f.name)
		if uses[name] > 0 && !slices.Contains(common, name) {
			common = append(common, name)
		}
		if len(groups) == 0 || groups[len(groups)-1].Key != "enc"+f.group {
			groups = append(groups, Group{Key: "enc" + f.group})
		}
		g := &groups[len(groups)-1]
		g.Names = append(g.Names, name)
	}
	slices.SortStableFunc(common, func(a, b string) int { return cmp.Compare(uses[b], uses[a]) })
	return append([]Group{{"encCommon", common[:4]}}, groups...)
}

var cleanName = strings.NewReplacer("-", "", "_", "", " ", "", "(", "", ")", "")

func Search(q string) []string {
	q = cleanName.Replace(strings.ToLower(q))
	var exact, partial []string
	for _, f := range formats {
		name := string(f.name)
		label := cleanName.Replace(strings.ToLower(f.name.Label()))
		if label == q || slices.Contains(strings.Fields(f.aliases), q) {
			exact = append(exact, name)
		} else if strings.Contains(label, q) || strings.Contains(f.aliases, q) {
			partial = append(partial, name)
		}
	}
	return append(exact, partial...)
}

// Preserve explicit choices that automatic detection cannot reproduce.
func (e Encoding) Preferred() Encoding {
	switch e {
	case UTF8, UTF8BOM, UTF16LE, UTF16BE:
		return ""
	}
	if lookup(e) == nil {
		return ""
	}
	return e
}
