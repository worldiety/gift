package clipboard

import (
	"slices"
	"strings"
	"testing"
	"unicode/utf16"
	"unicode/utf8"
)

// The conversion to and from CF_UNICODETEXT, which every machine can test.
// What it takes to talk to the real clipboard of Windows is in
// clipboard_windows_test.go.

func TestWindowsTextRoundTrips(t *testing.T) {
	for _, s := range []string{
		"",
		"Z3x!q9#Lk$2v%Bm^8n&Wp*4r(Ts)6u_Yh+0o=Ji{1e}Gc[5a]",
		"Grüße, 日本語, 🔑 and a \t tab",
		"first line\nsecond line\n",
		"https://example.com/callback?token=a.b-c_d~e",
	} {
		u, err := encodeWindowsText(s)
		if err != nil {
			t.Fatalf("encode %q: %v", s, err)
		}
		if got := decodeWindowsText(u); got != s {
			t.Errorf("round trip of %q gave %q", s, got)
		}
	}
}

func TestWindowsTextIsNULTerminatedWithCRLF(t *testing.T) {
	u, err := encodeWindowsText("a\nb\r\nc")
	if err != nil {
		t.Fatal(err)
	}
	want := append(utf16.Encode([]rune("a\r\nb\r\nc")), 0)
	if !slices.Equal(u, want) {
		t.Fatalf("encoded %v; want %v", u, want)
	}
}

func TestWindowsTextRefusesANUL(t *testing.T) {
	if _, err := encodeWindowsText("before\x00after"); err == nil {
		t.Fatal("a NUL inside the text was accepted; it would cut the text short on the clipboard")
	}
}

// A program that puts text on the clipboard owns the block and its size, and
// GlobalSize may round it up: the text ends at the first NUL, and a block
// without one ends at its end.
func TestWindowsTextEndsAtTheFirstNULOrTheEndOfTheBlock(t *testing.T) {
	block := append(utf16.Encode([]rune("token\r\n")), 0, 'x', 'y', 0)
	if got := decodeWindowsText(block); got != "token\n" {
		t.Fatalf("decoded %q; want %q", got, "token\n")
	}
	if got := decodeWindowsText(utf16.Encode([]rune("no terminator"))); got != "no terminator" {
		t.Fatalf("decoded %q; want %q", got, "no terminator")
	}
}

func TestWindowsTextReplacesALoneSurrogate(t *testing.T) {
	got := decodeWindowsText([]uint16{'a', 0xD800, 'b', 0})
	if !utf8.ValidString(got) || got != "a�b" {
		t.Fatalf("decoded %q; want valid UTF-8 with U+FFFD", got)
	}
}

// A huge clipboard is read only as far as the portable half keeps, and still
// far enough that it sees it has to cut, even when every pair of units is a
// CR LF that becomes one byte.
func TestWindowsTextReadsOnlyWhatTheCapKeeps(t *testing.T) {
	for _, line := range []string{"x", "\r\n"} {
		huge := utf16.Encode([]rune(strings.Repeat(line, 4*MaxBytes)))
		got := decodeWindowsText(huge)
		if len(got) <= MaxBytes {
			t.Errorf("with %q: read %d bytes, which the portable half would not see as too long", line, len(got))
		}
		if len(got) > 2*MaxBytes+2 {
			t.Errorf("with %q: read %d bytes of a clipboard that is cut at %d", line, len(got), MaxBytes)
		}
	}
}
