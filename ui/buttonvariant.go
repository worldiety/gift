package ui

import (
	"github.com/worldiety/gift"
	"github.com/worldiety/gift/geom"
)

// ButtonVariant is what a button looks like as a whole: its face, its
// shape, the press feedback and the colour of its label. It is the
// counterpart of SwiftUI's button styles, and [ButtonView.Variant] sets it.
//
// # Why the variant and the size are two values
//
// The variant says how much a button asks for attention, the size how large
// a control is. They are independent, and the height of a button is a
// function of its [ControlSize] alone: a prominent and a tinted button of one
// size are exactly as tall, so a dialog that puts "Cancel" beside "Delete"
// gets two buttons of one height without either call site knowing about the
// other. Letting the variant pick the height, a prominent button taller
// than the one next to it, is the mistake this type exists to rule out.
//
// # Every variant but the automatic one is a capsule
//
// Its radius is half its height at every size, as the buttons of iOS 26 are.
// A capsule costs the renderer what any rounded rectangle costs: one quad
// whose corners the shape shader rounds, the shadow of a prominent button a
// second quad in the same batch, its blur evaluated analytically and not by
// a pass over the screen.
type ButtonVariant uint8

const (
	// ButtonAutomatic is the face [Button] has always had: the control
	// colour of the theme, a hairline and a small radius, the button of a
	// desktop form or toolbar. It does not touch the label.
	ButtonAutomatic ButtonVariant = iota
	// ButtonProminent is the action a screen is for: a capsule filled with
	// the tint, a sheen from top to bottom and a soft shadow in the tint,
	// its label in [ColorOnAccent] and semibold. It lifts under the finger.
	// SwiftUI calls it borderedProminent.
	ButtonProminent
	// ButtonTinted is an action beside the prominent one, Cancel or Back: a
	// capsule in a wash of the tint, its label in the tint and semibold. It
	// lifts under the finger. SwiftUI calls it bordered.
	ButtonTinted
	// ButtonPlain is a label in the tint and nothing else until it is
	// pressed, the link-like action at the edge of a form. SwiftUI calls it
	// borderless.
	ButtonPlain
)

// ControlSize is how large a control is: the height of a button and the size
// of its label. [ButtonView.ControlSize] sets it; the default is
// [ControlRegular].
//
// There is no size below the regular one, as SwiftUI has small and mini for
// a dense desktop: the regular height is [ControlHitTarget], the floor of a
// finger, and a button is drawn as large as it is pressable.
type ControlSize uint8

const (
	// ControlRegular is 44 points high, [ControlHitTarget], with a label of
	// 17 points: every button of a form, a sheet or an alert.
	ControlRegular ControlSize = iota
	// ControlLarge is 52 points high with a label of 17: the buttons at the
	// foot of a screen that has one task, such as the steps of a setup.
	ControlLarge
	// ControlExtraLarge is 64 points high with a label of 20: the one action
	// a kiosk shows across the room, Start or Take a photo.
	ControlExtraLarge
)

// controlMetrics are the numbers of each [ControlSize]: the height, the size
// of a text label and of an icon label, and the inset of the label from
// the ends of the capsule.
var controlMetrics = [...]struct{ height, font, icon, inset float32 }{
	ControlRegular:    {44, 17, 20, 20},
	ControlLarge:      {52, 17, 22, 24},
	ControlExtraLarge: {64, 20, 26, 32},
}

func (s ControlSize) metrics() struct{ height, font, icon, inset float32 } {
	if int(s) >= len(controlMetrics) {
		s = ControlRegular
	}
	return controlMetrics[s]
}

// Height is the height of a button of this size, in logical pixels.
func (s ControlSize) Height() float32 { return s.metrics().height }

// FontSize is the size of the text label of a button of this size.
func (s ControlSize) FontSize() float32 { return s.metrics().font }

// IconSize is the size of the icon label of a button of this size.
func (s ControlSize) IconSize() float32 { return s.metrics().icon }

// Variant sets the look of the button; see [ButtonVariant].
//
//	ui.HStack(
//		ui.Button(ui.Text("Cancel"), cancel).Variant(ui.ButtonTinted).Flex(1),
//		ui.Button(ui.Text("Delete"), del).Variant(ui.ButtonProminent).Tint(ui.ColorDanger).Flex(1),
//	).Gap(12)
//
// A variant colours a label that is a [TextView] or an [IconView] of this
// package, or a [Stack] of them, where the label has no colour, size or
// font of its own; any other label is drawn as the caller made it. What the
// caller set on the button itself, a background, a radius, a state style, a
// shadow, a height or a padding, wins over what the variant would set.
func (b ButtonView) Variant(v ButtonVariant) ButtonView { b.variant = v; return b }

// ControlSize sets the size of the button; see [ControlSize]. It counts for
// every variant but [ButtonAutomatic].
func (b ButtonView) ControlSize(s ControlSize) ButtonView { b.size = s; return b }

// Tint sets the colour a variant is made of, [ColorAccent] unless set:
// [ColorDanger] for an action that destroys something.
func (b ButtonView) Tint(c Color) ButtonView { b.tint = c; return b }

// The washes of the tint, as fractions of it.
const (
	tintedFace        = 0.14
	tintedHover       = 0.19
	tintedPressed     = 0.24
	plainPressed      = 0.12
	prominentSheen    = 0.16
	disabledFace      = 0.07
	disabledLabel     = 0.32
	prominentShadowA  = 0.3
	labelInsetY       = 6
	prominentBlur     = 16
	prominentShadowDY = 5
)

// withVariant returns b with the look of its variant in every place the
// caller left open, and the label coloured for it; see
// [ButtonView.Variant]. It runs in [ButtonView.Build].
func (b ButtonView) withVariant() (ButtonView, bool) {
	m := b.size.metrics()
	tint := b.tint
	if tint == (Color{}) {
		tint = ColorAccent
	}
	t := ResolveColor(tint)
	white := RGB(255, 255, 255)

	var normal, hover, pressed ButtonStyle
	var fg Color
	var shadow *Shadow
	lift := false
	switch b.variant {
	case ButtonProminent:
		fg = ColorOnAccent
		normal = ButtonStyle{Background: lerpColor(t, white, prominentSheen), BackgroundTo: t}
		hover = ButtonStyle{Background: lerpColor(t, white, prominentSheen+0.06), BackgroundTo: lerpColor(t, white, 0.06)}
		pressed = ButtonStyle{Background: lerpColor(t, white, prominentSheen+0.12), BackgroundTo: lerpColor(t, white, 0.12)}
		if !b.disabled {
			shadow = &Shadow{Blur: prominentBlur, OffsetY: prominentShadowDY, Color: Fade(t, prominentShadowA)}
		}
		lift = true
	case ButtonTinted:
		fg = t
		normal = ButtonStyle{Background: Fade(t, tintedFace)}
		hover = ButtonStyle{Background: Fade(t, tintedHover)}
		pressed = ButtonStyle{Background: Fade(t, tintedPressed)}
		lift = true
	default: // ButtonPlain
		fg = t
		normal = ButtonStyle{Background: ColorClear}
		hover = ButtonStyle{Background: Fade(t, plainPressed/2)}
		pressed = ButtonStyle{Background: Fade(t, plainPressed)}
	}
	disabled := ButtonStyle{Background: Fade(ColorLabel, disabledFace)}
	if b.variant == ButtonPlain {
		disabled.Background = ColorClear
	}
	if b.disabled {
		fg = Fade(ColorLabel, disabledLabel)
	}

	if !b.style.isSet(bitBackground) {
		b = b.Style(normal)
	}
	if !b.style.isSet(bitBorder) {
		b.setBorder(Border{})
	}
	capsule := !b.style.isSet(bitRadius)
	if !b.hasHover {
		b.hover, b.hasHover = hover, true
	}
	if !b.hasPressed {
		b.pressed, b.hasPressed = pressed, true
	}
	if !b.hasDisabledStyle {
		b.disabledStyle, b.hasDisabledStyle = disabled, true
	}
	if shadow != nil && !b.style.isSet(bitShadow) {
		b.setShadow(*shadow)
	}
	if !b.hasLift {
		b.lift = lift
	}
	if !b.frame.hasH && !b.frame.hasMinH {
		b.setMinHeight(m.height)
	}
	if !b.frame.hasW && !b.frame.hasMinW {
		b.setMinWidth(m.height)
	}
	if !b.hasPadding {
		b.setPaddingInsets(geom.Insets{Top: labelInsetY, Bottom: labelInsetY, Left: m.inset, Right: m.inset})
		b.hasPadding = true
	}
	font := Font{}
	if b.variant != ButtonPlain {
		font = emphasisFont()
	}
	b.label = tintLabel(b.label, fg, m.font, m.icon, font)
	return b, capsule
}

// tintLabel gives a label of this package the colour, the size and the font
// of a variant where it has none of its own.
func tintLabel(v gift.View, fg Color, size, icon float32, font Font) gift.View {
	switch l := v.(type) {
	case TextView:
		if !l.hasFG {
			l.fg, l.hasFG = fg, true
		}
		if l.size <= 0 {
			l.size = size
		}
		if l.font.IsZero() {
			l.font = font
		}
		return l
	case IconView:
		if l.fg == (Color{}) {
			l.fg = fg
		}
		if l.size <= 0 {
			l.size = icon
		}
		return l
	case Stack:
		kids := make([]gift.View, len(l.children))
		for i, k := range l.children {
			kids[i] = tintLabel(k, fg, size, icon, font)
		}
		l.children = kids
		return l
	}
	return v
}

// emphasisFont is the semibold face of the family of the default font, or
// the nearest weight the family has, or the zero Font where the default font
// was not registered by family: the font of a prominent or tinted label.
func emphasisFont() Font {
	d := DefaultFont()
	if d.IsZero() {
		return Font{}
	}
	fonts.mu.RLock()
	var family string
	var style FontStyle
	found := false
	for k, f := range fonts.m {
		if f.f == d.f {
			family, style, found = k.family, k.style, true
			break
		}
	}
	fonts.mu.RUnlock()
	if !found {
		return Font{}
	}
	f, _ := ResolveFont(FontQuery{Family: family, Weight: WeightSemiBold, Style: style})
	return f
}
