package encoding

import (
	"slices"
	"strings"
	"unicode/utf8"
)

// The files of Stars! have one byte per character, in the character set of Windows (code page 1252). The strings of
// this module are UTF-8.

// windows1252 has the characters of the bytes 0x80 to 0x9F. The others are those of Unicode. The five bytes without
// character keep their value, so that nothing is lost.
var windows1252 = [32]rune{
	0x20AC, 0x81, 0x201A, 0x0192, 0x201E, 0x2026, 0x2020, 0x2021, 0x02C6, 0x2030, 0x0160, 0x2039, 0x0152, 0x8D, 0x017D, 0x8F,
	0x90, 0x2018, 0x2019, 0x201C, 0x201D, 0x2022, 0x2013, 0x2014, 0x02DC, 0x2122, 0x0161, 0x203A, 0x0153, 0x9D, 0x017E, 0x0178,
}

const firstOfWindows1252 = 0x80

// unknownCharacter replaces what the files cannot have, as Windows does.
const unknownCharacter = '?'

func toRune(b byte) rune {
	if i := int(b) - firstOfWindows1252; i >= 0 && i < len(windows1252) {
		return windows1252[i]
	}
	return rune(b)
}

// FromFile returns the text made of the characters of a file.
func FromFile(data []byte) string {
	var text strings.Builder
	for _, b := range data {
		text.WriteRune(toRune(b))
	}
	return text.String()
}

// ToFile returns the characters of a text as a file has them. Those that do not exist there become question marks, and
// bytes that are not UTF-8 stay as they are.
func ToFile(text string) []byte {
	data := make([]byte, 0, len(text))
	for i, r := range text {
		switch special := slices.Index(windows1252[:], r); {
		case r == utf8.RuneError && !strings.HasPrefix(text[i:], string(utf8.RuneError)):
			data = append(data, text[i])
		case special >= 0:
			data = append(data, byte(firstOfWindows1252+special)) //nolint:gosec // less than 0xA0
		case r < firstOfWindows1252 || r >= 0xA0 && r <= 0xFF:
			data = append(data, byte(r)) //nolint:gosec // checked just before
		default:
			data = append(data, unknownCharacter)
		}
	}
	return data
}

// Length is how many characters a text has in a file.
func Length(text string) int { return utf8.RuneCountInString(text) }
