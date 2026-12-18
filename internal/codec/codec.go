// Package codec reads a file's bytes as text and writes text back as bytes:
// which encoding the bytes are in, and the bytes an encoding spells for a
// text. It is pure, so the caller is the one that touches the file.
package codec

import (
	"bytes"
	"errors"
	"io"
	"strings"
	"unicode/utf8"

	textunicode "golang.org/x/text/encoding/unicode"
	"golang.org/x/text/transform"
)

// Encoding is how a file spells its characters.
type Encoding string

// The encodings the editor reads and writes. The names are the proper nouns
// of the encodings rather than locale keys: the status bar shows them as
// they are, and a reader of any language looks for the same name.
const (
	UTF8    Encoding = "UTF-8"
	UTF8BOM Encoding = "UTF-8 BOM"
	UTF16LE Encoding = "UTF-16 LE"
	UTF16BE Encoding = "UTF-16 BE"
	GB18030 Encoding = "GB18030"
)

// Decoded is a text and the encoding it was read in.
type Decoded struct {
	Text     string
	Encoding Encoding
}

// ErrUnknownEncoding is what Encode returns for an encoding the editor
// cannot write.
var ErrUnknownEncoding = errors.New("unknown encoding")

var (
	markUTF8    = []byte("\xef\xbb\xbf")
	markUTF16LE = []byte("\xff\xfe")
	markUTF16BE = []byte("\xfe\xff")
)

// Decode reads data as text, guessing the encoding the way a text editor
// does: a byte order mark first, then UTF-8, then the Chinese code page
// Windows writes without a mark.
func Decode(data []byte) Decoded {
	if enc, body, ok := splitMark(data); ok {
		if text, err := decode(body, enc); err == nil && utf8.ValidString(text) {
			return Decoded{Text: text, Encoding: enc}
		}
		// A mark whose body does not decode is not a mark: read it all.
	}
	if utf8.Valid(data) {
		return Decoded{Text: string(data), Encoding: UTF8}
	}
	// GB18030 is what Chinese Windows writes for text without a mark. Trust
	// it only when it reads back to the same bytes: its decoder repairs some
	// malformed input, and a repaired file would be saved back changed.
	if text, err := decode(data, GB18030); err == nil && roundTrips(text, GB18030, data) {
		return Decoded{Text: text, Encoding: GB18030}
	}
	// Nothing fits. Show the bytes as UTF-8 with the bad ones marked, so the
	// file is readable and its trouble is visible rather than silent.
	return Decoded{Text: strings.ToValidUTF8(string(data), "\uFFFD"), Encoding: UTF8}
}

// SniffBytes is how much of a file is enough to tell a text file from a
// binary one: more than any byte order mark, and all a binary format's
// header needs.
const SniffBytes = 8 << 10

// UTF-16 can contain zero bytes between characters. A UTF-8 BOM, on
// the other hand, is not evidence that embedded NULs are safe to render.
func LooksBinary(head []byte) bool {
	if enc, _, ok := splitMark(head); ok && (enc == UTF16LE || enc == UTF16BE) {
		return false
	}
	return bytes.IndexByte(head, 0) >= 0
}

var ErrBinary = errors.New("binary data in text document")

// A saved unmarked UTF-16 choice can explain zero bytes, but never an ELF
// header. Check again after decoding for NULs beyond the initial sample.
func BinaryInput(data []byte, enc Encoding) bool {
	if bytes.HasPrefix(data, []byte("\x7fELF")) {
		return true
	}
	return enc != UTF16LERaw && enc != UTF16BERaw && LooksBinary(data)
}

func DecodeDocument(data []byte, enc Encoding) (Decoded, error) {
	if BinaryInput(data, enc) {
		return Decoded{}, ErrBinary
	}
	doc, err := DecodeAs(data, enc)
	if err == nil && strings.IndexByte(doc.Text, 0) >= 0 {
		return Decoded{}, ErrBinary
	}
	return doc, err
}

// Encode writes text in enc, byte order mark included where the encoding
// has one.
func Encode(text string, enc Encoding) ([]byte, error) {
	switch enc {
	case UTF8, "":
		return []byte(text), nil
	case UTF8BOM:
		return append(append(make([]byte, 0, len(text)+len(markUTF8)), markUTF8...), text...), nil
	}
	c := encoderFor(enc)
	if c == nil {
		return nil, ErrUnknownEncoding
	}
	out, _, err := transform.Bytes(c, []byte(text))
	if err != nil {
		return nil, err
	}
	// Some legacy encoders accept aliases that decode to different characters.
	if !enc.unicode() {
		if !matches(transform.NewReader(bytes.NewReader(out), decoderFor(enc)), text) {
			return nil, ErrLossy
		}
	}
	return out, nil
}

var ErrLossy = errors.New("encoding would change the text or bytes")

func (enc Encoding) unicode() bool {
	switch enc {
	case UTF8, UTF8BOM, UTF16LE, UTF16BE, UTF16LERaw, UTF16BERaw:
		return true
	}
	return false
}

// Compare incrementally so checking a conversion never needs a second
// document-sized buffer. Both directions must consume the entire input.
func matches[T string | []byte](r io.Reader, want T) bool {
	var buf [16384]byte
	for {
		n, err := r.Read(buf[:])
		if n > len(want) || string(buf[:n]) != string(want[:n]) {
			return false
		}
		want = want[n:]
		if err != nil {
			return err == io.EOF && len(want) == 0
		}
	}
}

func Check(text string, enc Encoding) error {
	if enc.unicode() {
		return nil
	}
	encoder := encoderFor(enc)
	if encoder == nil {
		return ErrUnknownEncoding
	}
	encoded := transform.NewReader(strings.NewReader(text), encoder)
	if !matches(transform.NewReader(encoded, decoderFor(enc)), text) {
		return ErrLossy
	}
	return nil
}

// DecodeAs rejects replacement characters introduced by permissive decoders.
// A mismatched BOM is never removed implicitly.
func DecodeAs(data []byte, enc Encoding) (Decoded, error) {
	if enc == "" {
		return Decode(data), nil
	}
	if lookup(enc) == nil {
		return Decoded{}, ErrUnknownEncoding
	}
	body := data
	if marked, rest, ok := splitMark(data); ok && marked == enc {
		body = rest
	}
	text, err := decode(body, enc)
	if err != nil || !utf8.ValidString(text) || !roundTrips(text, enc, data) {
		return Decoded{}, ErrLossy
	}
	return Decoded{Text: text, Encoding: enc}, nil
}

// splitMark takes the byte order mark off data, if it has one.
func splitMark(data []byte) (Encoding, []byte, bool) {
	switch {
	case bytes.HasPrefix(data, markUTF8):
		return UTF8BOM, data[len(markUTF8):], true
	case bytes.HasPrefix(data, markUTF16LE):
		return UTF16LE, data[len(markUTF16LE):], true
	case bytes.HasPrefix(data, markUTF16BE):
		return UTF16BE, data[len(markUTF16BE):], true
	}
	return "", data, false
}

// decode reads data in enc. The mark, if the file has one, is already off.
func decode(data []byte, enc Encoding) (string, error) {
	c := decoderFor(enc)
	if c == nil {
		return string(data), nil
	}
	out, _, err := transform.Bytes(c, data)
	if err != nil {
		return "", err
	}
	return string(out), nil
}

// roundTrips tells whether enc writes text back as exactly data.
func roundTrips(text string, enc Encoding, data []byte) bool {
	switch enc {
	case UTF8:
		return text == string(data)
	case UTF8BOM:
		return bytes.HasPrefix(data, markUTF8) && text == string(data[len(markUTF8):])
	}
	return matches(transform.NewReader(strings.NewReader(text), encoderFor(enc)), data)
}

// decoderFor is the decoder of enc, nil for the encodings Go reads itself.
// The marks are handled here, so the decoders leave them alone.
func decoderFor(enc Encoding) transform.Transformer {
	switch enc {
	case UTF16LE:
		return textunicode.UTF16(textunicode.LittleEndian, textunicode.IgnoreBOM).NewDecoder()
	case UTF16BE:
		return textunicode.UTF16(textunicode.BigEndian, textunicode.IgnoreBOM).NewDecoder()
	}
	if f := lookup(enc); f != nil && f.codec != nil {
		return f.codec.NewDecoder()
	}
	return nil
}

// encoderFor is the encoder of enc, which writes the mark the encoding has.
func encoderFor(enc Encoding) transform.Transformer {
	switch enc {
	case UTF16LE:
		return textunicode.UTF16(textunicode.LittleEndian, textunicode.UseBOM).NewEncoder()
	case UTF16BE:
		return textunicode.UTF16(textunicode.BigEndian, textunicode.UseBOM).NewEncoder()
	}
	if f := lookup(enc); f != nil && f.codec != nil {
		return f.codec.NewEncoder()
	}
	return nil
}

// DecodeSaved uses the recorded encoding when the same bytes could be read
// two ways. Older copies without a known encoding still use detection.
func DecodeSaved(data []byte, enc Encoding) string {
	if enc == UTF8 && utf8.Valid(data) {
		return string(data)
	}
	if doc, err := DecodeAs(data, enc); err == nil {
		return doc.Text
	}
	return Decode(data).Text
}
