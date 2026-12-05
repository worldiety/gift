package system

import (
	"encoding/binary"
	"path"
)

// A kiosk shows no mouse pointer. The program hides its own, but labwc
// draws one of its own wherever the pointer is until the first touch moves
// it over the program, at the start of every session in the middle of the
// screen. The session gets a cursor theme of its own instead, every cursor
// of which is a single transparent pixel, named in the environment of labwc
// (XCURSOR_PATH, XCURSOR_THEME), which its children inherit.

// hiddenTheme is the name of the theme.
const hiddenTheme = "gift-kiosk-hidden"

// cursorDir is where the theme of a kiosk lies, for XCURSOR_PATH.
func cursorDir(name string) string { return configDir(name) + "/icons" }

// cursorNames are the names a compositor and its clients ask a theme for,
// the CSS names and the older X11 ones.
var cursorNames = []string{
	"default", "left_ptr", "arrow", "top_left_arrow", "pointer", "hand1", "hand2",
	"text", "xterm", "ibeam", "vertical-text", "wait", "watch", "progress", "left_ptr_watch",
	"crosshair", "cross", "move", "fleur", "grab", "grabbing", "all-scroll", "not-allowed",
	"no-drop", "help", "question_arrow", "context-menu", "cell", "copy", "alias",
	"col-resize", "row-resize", "n-resize", "s-resize", "e-resize", "w-resize",
	"ne-resize", "nw-resize", "se-resize", "sw-resize", "ew-resize", "ns-resize",
	"nesw-resize", "nwse-resize", "sb_h_double_arrow", "sb_v_double_arrow",
	"top_side", "bottom_side", "left_side", "right_side", "top_left_corner",
	"top_right_corner", "bottom_left_corner", "bottom_right_corner", "X_cursor", "pirate",
}

// hiddenCursor is an Xcursor file with one image of one transparent pixel
// at the nominal size of 24: the header, one entry of the table of contents
// and the image chunk, little endian.
func hiddenCursor() []byte {
	const image, size = 0xfffd0002, 24
	words := []uint32{
		0x72756358,      // "Xcur"
		16,              // the size of the header
		0x10000,         // version
		1,               // entries in the table of contents
		image, size, 28, // the entry: type, nominal size, position
		36, image, size, 1, // the chunk: its header size, type, nominal size, version
		1, 1, 0, 0, 0, // width, height, hot spot and delay
		0, // the pixel, ARGB
	}
	b := make([]byte, 4*len(words))
	for i, w := range words {
		binary.LittleEndian.PutUint32(b[4*i:], w)
	}
	return b
}

// hiddenThemeFiles are the files of the theme below the directory of
// XCURSOR_PATH, by their path relative to it.
func hiddenThemeFiles() map[string][]byte {
	files := map[string][]byte{
		path.Join(hiddenTheme, "index.theme"): []byte("[Icon Theme]\nName=" + hiddenTheme + "\nComment=No pointer: a kiosk is touched\n"),
	}
	cur := hiddenCursor()
	for _, n := range cursorNames {
		files[path.Join(hiddenTheme, "cursors", n)] = cur
	}
	return files
}
