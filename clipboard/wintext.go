package clipboard

import (
	"errors"
	"strings"
	"unicode/utf16"
)

// The conversion between a string and CF_UNICODETEXT, the text format of the
// Windows clipboard. It lives outside clipboard_windows.go so that its tests
// run on every machine; the calls that need Windows stay there.

// decodeWindowsText turns the CF_UNICODETEXT of the clipboard into a string:
// up to the first NUL, or the end of the block if a careless program left it
// out, with CR LF as LF.
//
// It reads at most [readUnits], so that a megabyte on the clipboard is not
// converted only to be cut off, while the portable half still sees that it
// has to cut. A surrogate without its partner becomes U+FFFD, so the result
// is always valid UTF-8.
func decodeWindowsText(units []uint16) string {
	if len(units) > readUnits {
		units = units[:readUnits]
	}
	for i, u := range units {
		if u == 0 {
			units = units[:i]
			break
		}
	}
	return strings.ReplaceAll(string(utf16.Decode(units)), "\r\n", "\n")
}

// readUnits is the most UTF-16 units [decodeWindowsText] reads. The fewest
// bytes of UTF-8 a unit can become is half of one, as the CR of a CR LF that
// turns into one LF, so this many units give more than [MaxBytes], and the
// bytes of the last of them lie past the cap: stopping there changes nothing
// the portable half keeps.
const readUnits = 2 * (MaxBytes + 1)

// encodeWindowsText is CF_UNICODETEXT of s: UTF-16 with CR LF between the
// lines and a NUL at the end. A NUL inside s would end the text early on the
// way out, so it is refused rather than cut silently.
func encodeWindowsText(s string) ([]uint16, error) {
	if strings.IndexByte(s, 0) >= 0 {
		return nil, errors.New("gift/clipboard: refusing to copy text that contains a NUL character")
	}
	s = strings.ReplaceAll(strings.ReplaceAll(s, "\r\n", "\n"), "\n", "\r\n")
	return append(utf16.Encode([]rune(s)), 0), nil
}
