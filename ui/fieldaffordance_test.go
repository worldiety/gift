package ui_test

import (
	"testing"

	"github.com/worldiety/gift"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/gifttest"
	"github.com/worldiety/gift/icon/outline"
	"github.com/worldiety/gift/render"
	"github.com/worldiety/gift/ui"
)

// outlineStrokes counts the outlines painted in colour c.
func outlineStrokes(h *gifttest.Harness, c ui.Color) int {
	want := ui.ResolveColor(c)
	n := 0
	for _, op := range h.Ops() {
		if op.Kind == render.OpStrokeRoundRect && op.Color == want {
			n++
		}
	}
	return n
}

// shadeFills counts the rounded fills painted in colour c.
func shadeFills(h *gifttest.Harness, c ui.Color) int {
	want := ui.ResolveColor(c)
	n := 0
	for _, op := range h.Ops() {
		if op.Kind == render.OpFillRoundRect && op.Color == want {
			n++
		}
	}
	return n
}

func fieldsHarness(t *testing.T) *gifttest.Harness {
	return fontHarness(t, ui.VStack(
		ui.TextField(ui.NewTextEditor("")).Key("field").Frame(200, 30),
		ui.TextArea(ui.NewTextEditor("")).Key("area").Frame(200, 60),
		ui.TextField(ui.NewTextEditor("")).Key("disabled").Frame(200, 30).Disabled(true),
		ui.Button(probe(60, 20), func() {}).Key("button"),
	).Gap(8))
}

func fontHarness(t *testing.T, v gift.View) *gifttest.Harness {
	t.Helper()
	return gifttest.New(t, gifttest.Options{View: v, Size: geom.Sz(400, 300), Font: loadTestFont(t)})
}

// The mouse shows the I-beam over a field and the arrow elsewhere.
func TestTextFieldCursor(t *testing.T) {
	h := fieldsHarness(t)
	for key, want := range map[string]gift.Cursor{
		"field":    gift.CursorText,
		"area":     gift.CursorText,
		"disabled": gift.CursorDefault,
		"button":   gift.CursorDefault,
	} {
		h.Find(gifttest.ByKey(key)).Hover()
		h.Settle()
		if got := h.App().Cursor(); got != want {
			t.Errorf("over %s the cursor is %v, want %v", key, got, want)
		}
	}
}

// A selection dragged out of the field keeps the I-beam until the button is released.
func TestTextFieldCursorFollowsThePress(t *testing.T) {
	h := fieldsHarness(t)
	a := h.App()
	field := h.Find(gifttest.ByKey("field")).Center()
	outside := h.Find(gifttest.ByKey("button")).Center()
	a.BeginInput(0)
	a.PointerMove(gift.MousePointer, gift.PointerMouse, field)
	a.PointerDown(gift.MousePointer, gift.PointerMouse, field)
	a.PointerMove(gift.MousePointer, gift.PointerMouse, outside)
	if got := a.Cursor(); got != gift.CursorText {
		t.Errorf("while dragging out of the field the cursor is %v", got)
	}
	a.PointerUp(gift.MousePointer, gift.PointerMouse, outside)
	if got := a.Cursor(); got != gift.CursorDefault {
		t.Errorf("after the release over the button the cursor is %v", got)
	}
}

// Without a mouse there is no cursor to shape.
func TestCursorWithoutMouse(t *testing.T) {
	h := fieldsHarness(t)
	h.Find(gifttest.ByKey("field")).Tap()
	if got := h.App().Cursor(); got != gift.CursorDefault {
		t.Errorf("after a tap the cursor is %v", got)
	}
}

// A field answers the mouse with a darker border, and a field clicked into shows the focus
// ring, which a clicked button does not.
func TestTextFieldHoverAndFocus(t *testing.T) {
	for _, key := range []string{"field", "area"} {
		t.Run(key, func(t *testing.T) {
			h := fieldsHarness(t)
			h.Settle()
			if n := outlineStrokes(h, ui.ColorSecondaryLabel); n != 0 {
				t.Fatalf("%d hover borders at rest", n)
			}
			if n := outlineStrokes(h, ui.ColorAccent); n != 0 {
				t.Fatalf("%d focus rings at rest", n)
			}

			h.Find(gifttest.ByKey(key)).Hover()
			h.Settle()
			if n := outlineStrokes(h, ui.ColorSecondaryLabel); n != 1 {
				t.Errorf("%d hover borders under the mouse, want 1", n)
			}

			h.Find(gifttest.ByKey(key)).Click()
			h.Settle()
			if n := outlineStrokes(h, ui.ColorAccent); n != 1 {
				t.Errorf("%d focus rings after a click, want 1", n)
			}
			// The ring replaces the hover border; it does not sit on top of it.
			if n := outlineStrokes(h, ui.ColorSecondaryLabel); n != 0 {
				t.Errorf("%d hover borders on the focused field", n)
			}

			h.Find(gifttest.ByKey("button")).Click()
			h.Settle()
			if n := outlineStrokes(h, ui.ColorAccent); n != 0 {
				t.Errorf("%d focus rings after clicking the button", n)
			}
		})
	}
}

// The label of a menu is shaded under the mouse and while its menu is open, like a button.
func TestMenuLabelHover(t *testing.T) {
	h := fontHarness(t, ui.VStack(
		ui.Menu(ui.Icon(outline.DotsHorizontal), ui.MenuItem("Eins", func() {})).Key("menu"),
		probe(60, 20).Key("elsewhere"),
	).Gap(40))
	hover, open := ui.Fade(ui.ColorLabel, 0.05), ui.Fade(ui.ColorLabel, 0.1)
	label := h.Find(gifttest.ByType("ui.menuButton"))
	h.Settle()
	if n := shadeFills(h, hover); n != 0 {
		t.Fatalf("%d shades at rest", n)
	}

	label.Hover()
	h.Settle()
	if n := shadeFills(h, hover); n != 1 {
		t.Errorf("%d shades under the mouse, want 1", n)
	}

	h.MoveTo(h.Find(gifttest.ByKey("elsewhere")).Center())
	h.Settle()
	if n := shadeFills(h, hover); n != 0 {
		t.Errorf("%d shades after the mouse left", n)
	}

	label.Click()
	h.Settle()
	if n := shadeFills(h, open); n < 1 {
		t.Errorf("no shade while the menu is open")
	}
}
