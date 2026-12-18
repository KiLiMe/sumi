package codec

import "testing"

func TestCatalogRoundTrips(t *testing.T) {
	for _, f := range formats {
		enc := f.name
		data, err := Encode("Sumi\r\n", enc)
		if err != nil {
			t.Fatal(enc, err)
		}
		doc, err := DecodeAs(data, enc)
		if err != nil || doc.Text != "Sumi\r\n" || doc.Encoding != enc {
			t.Fatal(enc, doc, err)
		}
	}
	for enc, text := range map[Encoding]string{GBK: "中文", "Big5": "繁體", "Shift_JIS": "日本語", "EUC-KR": "한국어", "Windows-1251": "Привет", UTF16LERaw: "中😀", UTF16BERaw: "中😀"} {
		data, err := Encode(text, enc)
		if err != nil {
			t.Fatal(enc, err)
		}
		doc, err := DecodeAs(data, enc)
		if err != nil || doc.Text != text {
			t.Fatal(enc, doc, err)
		}
	}
	for _, enc := range []Encoding{GBK, "Windows-1252", "Shift_JIS"} {
		if Check("😀", enc) == nil {
			t.Fatal(enc)
		}
	}
	for _, enc := range []Encoding{UTF8, UTF16LE, UTF16BERaw, GBK} {
		if _, err := DecodeAs([]byte{0xff}, enc); err == nil {
			t.Fatal(enc)
		}
	}
}

func TestEncodingAliases(t *testing.T) {
	for q, want := range map[string]string{"65001": "UTF-8", "936": "GBK", "utf8": "UTF-8", "sjis": "Shift_JIS", "latin-1": "ISO-8859-1", "cp1251": "Windows-1251"} {
		got := Search(q)
		if len(got) == 0 || got[0] != want {
			t.Fatal(q, got)
		}
	}
}
