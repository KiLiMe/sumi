package codec

import (
	"bytes"
	"testing"
)

// The bytes of the same text, as each encoding writes them.
var samples = []struct {
	name string
	data []byte
	enc  Encoding
	text string
}{
	{"utf8", []byte("hello\nworld"), UTF8, "hello\nworld"},
	{"utf8 bom", []byte("\xef\xbb\xbfhi"), UTF8BOM, "hi"},
	{"utf16le", []byte("\xff\xfeh\x00i\x00"), UTF16LE, "hi"},
	{"utf16be", []byte("\xfe\xff\x00h\x00i"), UTF16BE, "hi"},
	{"gb18030", []byte{0xd6, 0xd0, 0xce, 0xc4}, GB18030, "中文"},
	{"empty", nil, UTF8, ""},
}

func TestDecodeNamesTheEncoding(t *testing.T) {
	for _, s := range samples {
		got := Decode(s.data)
		if got.Encoding != s.enc || got.Text != s.text {
			t.Errorf("Decode(%s) = %q as %s, want %q as %s", s.name, got.Text, got.Encoding, s.text, s.enc)
		}
	}
}

// A file read and saved again with no change must come out byte for byte:
// anything else rewrites the user's file behind their back.
func TestDecodeThenEncodeKeepsTheBytes(t *testing.T) {
	for _, s := range samples {
		if s.name == "empty" {
			continue
		}
		got := Decode(s.data)
		out, err := Encode(got.Text, got.Encoding)
		if err != nil {
			t.Fatalf("Encode(%s): %v", s.name, err)
		}
		if !bytes.Equal(out, s.data) {
			t.Errorf("%s came back as % x, want % x", s.name, out, s.data)
		}
	}
}

// Bytes in no encoding the editor knows still read as text: the marks say
// which bytes were bad, and the file opens rather than refusing.
func TestUndecodableBytesReadAsUtf8(t *testing.T) {
	got := Decode([]byte{0xff, 0xff})
	if got.Encoding != UTF8 {
		t.Errorf("Decode of undecodable bytes named %s, want %s", got.Encoding, UTF8)
	}
	if got.Text != "\uFFFD" {
		// A run of bad bytes is one mark, not one per byte.
		t.Errorf("Decode of undecodable bytes = %q, want a replacement character", got.Text)
	}
}

func TestEncodeUnknownEncoding(t *testing.T) {
	if _, err := Encode("text", Encoding("EBCDIC")); err != ErrUnknownEncoding {
		t.Errorf("Encode in an unknown encoding returned %v, want %v", err, ErrUnknownEncoding)
	}
}

// A text with no encoding named is written as UTF-8: a new file has no
// other source of truth.
func TestEncodeWithoutAnEncodingIsUtf8(t *testing.T) {
	out, err := Encode("中文", "")
	if err != nil || string(out) != "中文" {
		t.Errorf("Encode with no encoding = %q, %v", out, err)
	}
}

// TestLooksBinary: a zero byte is what makes a file binary, except in the
// encodings made of them, which say so with a mark first. The signature of a
// format is not what is looked for — a format that carries no zero byte in
// its first bytes is read as the text it is not.
func TestLooksBinary(t *testing.T) {
	for _, tc := range []struct {
		name string
		head []byte
		want bool
	}{
		{"empty", nil, false},
		{"ascii", []byte("package app\n"), false},
		{"utf8 text", []byte("中文\n"), false},
		{"utf8 bom", []byte("\xef\xbb\xbfhi"), false},
		{"utf16le", []byte("\xff\xfeh\x00i\x00"), false},
		{"utf16be", []byte("\xfe\xff\x00h\x00i"), false},
		{"gb18030", []byte{0xd6, 0xd0, 0xce, 0xc4}, false},
		{"png", []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR"), true},
		{"7z", []byte("7z\xbc\xaf\x27\x1c\x00\x04"), true},
		{"signature without a zero byte", []byte("7z\xbc\xaf\x27\x1c"), false},
		{"zero byte in text", []byte("hello\x00world"), true},
	} {
		if got := LooksBinary(tc.head); got != tc.want {
			t.Errorf("%s: LooksBinary = %v, want %v", tc.name, got, tc.want)
		}
	}
}

func TestDocumentBinaryGuard(t *testing.T) {
	for _, data := range [][]byte{[]byte("\x7fELF"), []byte("\xef\xbb\xbfhi\x00"), []byte("\xff\xfeh\x00\x00\x00"), append(bytes.Repeat([]byte("a"), SniffBytes+1), 0)} {
		if _, err := DecodeDocument(data, ""); err != ErrBinary {
			t.Fatalf("binary accepted: %v", err)
		}
	}
	for _, enc := range []Encoding{UTF16LE, UTF16BE, UTF16LERaw, UTF16BERaw} {
		data, err := Encode("A中文", enc)
		if err != nil {
			t.Fatal(err)
		}
		doc, err := DecodeDocument(data, enc.Preferred())
		if err != nil || doc.Text != "A中文" {
			t.Fatal(enc, doc, err)
		}
	}
}
