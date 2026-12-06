// Package ttf holds the files of the Inter typeface that package inter
// registers with gift, for a program that draws text without gift, such as
// the screen of cmd/kiosk-installer while it updates: it depends on nothing.
// See package inter for their provenance and their licence, the SIL Open
// Font License 1.1, whose text is in ../LICENSE.txt.
package ttf

import _ "embed"

// Regular and Bold are Inter-Regular.ttf and Inter-Bold.ttf of Inter v4.1,
// unmodified. They are shared and must not be changed.
var (
	//go:embed Inter-Regular.ttf
	Regular []byte
	//go:embed Inter-Bold.ttf
	Bold []byte
)
