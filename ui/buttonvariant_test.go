package ui_test

import (
	"testing"

	"github.com/worldiety/gift"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/gifttest"
	"github.com/worldiety/gift/render"
	"github.com/worldiety/gift/ui"
)

func variantHarness(t *testing.T, root func() gift.View) *gifttest.Harness {
	t.Helper()
	h := gifttest.New(t, gifttest.Options{
		Theme: ui.LightTheme(), Font: loadTestFont(t), Size: geom.Sz(480, 240),
		Root: func(*gift.Context) gift.View { return root() },
	})
	h.Settle()
	return h
}

// The dialog the variants exist for: Cancel beside Delete, one tinted and
// one prominent, are one height at every size, the height of the size.
func TestButtonsOfOneSizeAreOneHeightWhateverTheirVariant(t *testing.T) {
	for _, size := range []ui.ControlSize{ui.ControlRegular, ui.ControlLarge, ui.ControlExtraLarge} {
		h := variantHarness(t, func() gift.View {
			return ui.VStack(ui.HStack(
				ui.Button(ui.Text("Abbrechen"), func() {}).Variant(ui.ButtonTinted).ControlSize(size).Key("cancel").Flex(1),
				ui.Button(ui.Text("Alle löschen"), func() {}).Variant(ui.ButtonProminent).Tint(ui.ColorDanger).ControlSize(size).Key("delete").Flex(1),
				ui.Button(ui.Text("Mehr"), func() {}).Variant(ui.ButtonPlain).ControlSize(size).Key("more"),
			).Gap(12))
		})
		want := size.Height()
		for _, key := range []string{"cancel", "delete", "more"} {
			if got := h.Find(gifttest.ByKey(key)).LayoutBounds().Height(); got != want {
				t.Errorf("size %d: %s is %v high, want %v", size, key, got, want)
			}
		}
	}
}

// faceOf is the op that fills the face of the button at key.
func faceOf(t *testing.T, h *gifttest.Harness, key string) render.Op {
	t.Helper()
	b := h.Find(gifttest.ByKey(key)).Bounds()
	for i, op := range h.Ops() {
		if op.Kind != render.OpFillRoundRect && op.Kind != render.OpFillRect {
			continue
		}
		if r := h.List().DeviceXform(i).TransformRect(op.Bounds); r == b {
			return op
		}
	}
	t.Fatalf("no face of %s at %v", key, b)
	return render.Op{}
}

// A variant is a capsule at every height, also where a second line makes
// the button taller than its size.
func TestAVariantIsACapsule(t *testing.T) {
	h := variantHarness(t, func() gift.View {
		return ui.VStack(
			ui.Button(ui.Text("Weiter"), func() {}).Variant(ui.ButtonProminent).ControlSize(ui.ControlLarge).Key("next"),
			ui.Button(ui.Text("Zurück"), func() {}).Variant(ui.ButtonTinted).Frame(200, 70).Key("tall"),
		).Gap(8)
	})
	if r := faceOf(t, h, "next").CornerRadius; r != 26 {
		t.Errorf("a large button has a radius of %v, want 26", r)
	}
	if r := faceOf(t, h, "tall").CornerRadius; r != 35 {
		t.Errorf("a button framed 70 high has a radius of %v, want 35", r)
	}
}

// glyphColour is the colour of the first text drawn inside the button at
// key.
func glyphColour(t *testing.T, h *gifttest.Harness, key string) render.Color {
	t.Helper()
	b := h.Find(gifttest.ByKey(key)).Bounds()
	for i, op := range h.Ops() {
		r := h.List().DeviceXform(i).TransformRect(op.Bounds)
		if op.Kind == render.OpGlyphs && b.Contains(geom.Pt((r.Min.X+r.Max.X)/2, (r.Min.Y+r.Max.Y)/2)) {
			return op.Color
		}
	}
	t.Fatalf("no text in %s", key)
	return render.Color{}
}

// The label takes the colour of the variant, and keeps its own where it has
// one.
func TestAVariantColoursALabelWithoutAColourOfItsOwn(t *testing.T) {
	red := ui.RGB(200, 0, 0)
	h := variantHarness(t, func() gift.View {
		return ui.VStack(
			ui.Button(ui.Text("Drucken"), func() {}).Variant(ui.ButtonProminent).Key("prominent"),
			ui.Button(ui.Text("Abbrechen"), func() {}).Variant(ui.ButtonTinted).Key("tinted"),
			ui.Button(ui.HStack(ui.Text("Löschen")), func() {}).Variant(ui.ButtonPlain).Tint(ui.ColorDanger).Key("plain"),
			ui.Button(ui.Text("Eigen").Foreground(red), func() {}).Variant(ui.ButtonProminent).Key("own"),
		).Gap(8)
	})
	for key, want := range map[string]ui.Color{
		"prominent": ui.ColorOnAccent, "tinted": ui.ColorAccent, "plain": ui.ColorDanger, "own": red,
	} {
		if got := glyphColour(t, h, key); got != render.Color(ui.ResolveColor(want)) {
			t.Errorf("%s: the label is %v, want %v", key, got, ui.ResolveColor(want))
		}
	}
}

// What the caller set on the button wins over the variant.
func TestWhatTheCallerSetWinsOverTheVariant(t *testing.T) {
	h := variantHarness(t, func() gift.View {
		return ui.VStack(
			ui.Button(ui.Text("Hoch"), func() {}).Variant(ui.ButtonProminent).MinHeight(60).Key("high"),
			ui.Button(ui.Text("Eckig"), func() {}).Variant(ui.ButtonTinted).CornerRadius(8).Key("square"),
		).Gap(8)
	})
	if got := h.Find(gifttest.ByKey("high")).LayoutBounds().Height(); got != 60 {
		t.Errorf("MinHeight(60) gave %v", got)
	}
	if r := faceOf(t, h, "square").CornerRadius; r != 8 {
		t.Errorf("CornerRadius(8) gave %v", r)
	}
}

// A prominent button casts a shadow in its tint, and a disabled one none.
func TestADisabledProminentButtonCastsNoShadow(t *testing.T) {
	for _, disabled := range []bool{false, true} {
		h := variantHarness(t, func() gift.View {
			return ui.VStack(ui.Button(ui.Text("Senden"), func() {}).Variant(ui.ButtonProminent).Disabled(disabled))
		})
		shadows := 0
		for _, op := range h.Ops() {
			if op.Kind == render.OpShadow {
				shadows++
			}
		}
		if want := map[bool]int{false: 1, true: 0}[disabled]; shadows != want {
			t.Errorf("disabled=%v: %d shadows, want %d", disabled, shadows, want)
		}
	}
}

// The alert of gift puts its choices side by side as capsules of one
// height.
func TestTheChoicesOfAnAlertAreCapsulesOfOneHeight(t *testing.T) {
	h := variantHarness(t, func() gift.View {
		return ui.Alert("Alle Bilder löschen?", "Das kann nicht rückgängig gemacht werden.",
			ui.AlertCancel("Abbrechen", func() {}),
			ui.AlertDestructive("Löschen", func() {}),
		)
	})
	a, b := h.Find(gifttest.ByKey("alert-button-0")), h.Find(gifttest.ByKey("alert-button-1"))
	if a.LayoutBounds().Height() != ui.ControlRegular.Height() || b.LayoutBounds().Height() != ui.ControlRegular.Height() {
		t.Fatalf("the choices are %v and %v high, want %v", a.LayoutBounds().Height(), b.LayoutBounds().Height(), ui.ControlRegular.Height())
	}
	if r := faceOf(t, h, "alert-button-1").CornerRadius; r != ui.ControlRegular.Height()/2 {
		t.Errorf("the destructive choice has a radius of %v", r)
	}
}
