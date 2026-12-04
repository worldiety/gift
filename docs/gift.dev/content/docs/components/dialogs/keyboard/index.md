---
title: Keyboard
---

`ui.OnScreenKeyboard` is gift's own on-screen keyboard for touch kiosks without a hardware keyboard. It has
layouts for German, English, French, Spanish, Polish, Romanian and Russian, a digit row, a symbol page, shift,
space, backspace, enter and a key that puts it away. A language key switches the layout, and a long press on a
letter offers its accents. Its keys deliver the same input as a physical keyboard, so a text field cannot tell
them apart.

You place the keyboard once, in the window, and turn it on for the whole process. From then on it slides in when
a text field takes the focus and slides out when the field loses it. While it shows, the rest of the window is
laid out in the space above it; the window makes the room at once, and the keyboard moves over it.

{{< gallery-shot >}}

{{< gallery-code >}}

## Usage

**Turn it on in main.** The keyboard is off by default, because gift cannot tell a kiosk from a desktop: on a
Raspberry Pi under X11 a touchscreen reports itself as a mouse. Say it once, before the app runs:

```go
func main() {
	ui.SetOnScreenKeyboard(nil, true)

	app := gift.New(gift.Options{Root: screen})
	// ...
}
```

The first argument is the `*gift.App` to rebuild. Pass `nil` in main, where nothing is on screen yet. If you
flip the switch while the app runs, pass the app so the change shows at once, and call it on the UI goroutine.
`ui.OnScreenKeyboardEnabled()` reports the current state.

**Place it as a direct child of the window.** Pass `ui.OnScreenKeyboard()` as the last child of the
[Window](../../layout/window/) and align the window to the bottom:

```go
func screen(ctx *gift.Context) gift.View {
	return ui.Window(form, ui.OnScreenKeyboard()).Align(geom.Bottom)
}
```

Until the switch is on and a field asks for it, the keyboard draws nothing and takes no space. On Android and iOS it
needs no switch, unless `Config.NoNativeKeyboard` is set: it serves `DateField` and `TimeField` and stays down while the
system keyboard serves the other fields; see [Android and iOS](../../../concepts/mobile/). A
[ZStack](../../layout/zstack/) works the same way as a window, because a window is a ZStack.

**A focused text field brings it up.** With the switch on, a [TextField](../../basic/text-field/) asks for the
keyboard when it gains the focus and withdraws the request when it loses it. Moving from one field to the next
keeps the keyboard up. Tapping a key does not take the focus away from the field. The keyboard goes away when
the user

- taps the key in its bottom right corner,
- taps next to the keyboard on something that cannot take the focus, such as the page or a scroll view,
- moves the focus to a control that is not a text field,
- presses escape on a hardware keyboard,
- goes back with Android's back button or back gesture; that back does nothing else. The system keyboard of
  Android takes back for itself before gift sees it, and goes down as well.

To put it away from your own code, for example from the action of a "Done" button, call
`DismissSoftKeyboard()` on the `*gift.App` that `gift.New` returned, on the UI goroutine. It blurs the focused
field and reports whether a keyboard was up. A custom view's event handler calls
`ctx.DismissSoftKeyboard()` on its `*gift.EventContext` instead.

**The content moves out of the way.** While the keyboard shows, the other children of the window are laid out
in the part above it. A scroll view gets a shorter viewport, and the focused field is scrolled into view in
that viewport. A button pinned to the bottom of the screen stays above the keys. A form that does not fill the
window is aligned to the bottom of the free space, as in the screenshot. When the keyboard goes away, the
content gets the whole window back. The window's background still covers the area behind the keyboard.

**AvoidKeyboard(false) lets it cover the content.** That is right for a screen that must not re-flow while
someone types, such as a full screen camera preview with one field on top. Do not use it for a form:

```go
return ui.Window(preview, ui.OnScreenKeyboard()).Align(geom.Bottom).AvoidKeyboard(false)
```

Avoidance only works when the keyboard is a direct child of the window or ZStack and the window is aligned to
its top or bottom edge. A keyboard wrapped in another container is laid out like any other child. In those
compositions the keyboard covers part of a scroll view, and a scroll view can only lift a field as far as it
can still scroll. Leave room under the last field with `ui.OnScreenKeyboardHeight()`, the height the keyboard
takes in logical pixels with its default padding and without a `Frame`; a keyboard you pad or frame differently
is off by the difference:

```go
form := ui.VStack(fields...).Gap(12)
return ui.VScroll(form.PaddingInsets(geom.Insets{Bottom: ui.OnScreenKeyboardHeight()}))
```

**Put a Modal inside the window.** A [Modal](../modal/) goes next to the keyboard, not around it:
`ui.Window(ui.Modal(screen, sheet), ui.OnScreenKeyboard()).Align(geom.Bottom)`. Then the scrim and the sheet are laid out above
the keyboard. With the keyboard inside the modal's content it ends up under the scrim, where no key can be
pressed.

**Styling.** The keyboard uses semantic colors: the panel is `ui.ColorSurface` with a `ui.ColorSeparator`
hairline, a key is `ui.ColorControl`, a pressed key `ui.ColorControlPressed` and an armed shift key
`ui.ColorAccent`. `Background`, `Border`, `KeyFace`, `PressedKeyFace`, `ShiftColor`, `Foreground`, `Font` and
`FontSize` replace them. The keys keep their height whatever you set: they are 44 logical pixels tall, a
fingertip, and `FontSize` only changes the labels. Their width follows the width of the keyboard. A `Frame` with less height than the five rows need clips
the bottom rows, and `Clip(false)` panics.

```go
ui.OnScreenKeyboard().
	KeyFace(ui.ColorSurface).
	FontSize(20).
	Background(ui.ColorBackground)
```

**What it is not.** It is not an IME: it has no composition for Chinese, Japanese or Korean, no prediction, no
arrow keys and no tab. A user places the caret by touching the text.

**Testing.** A key is not a node, so a `gifttest` selector cannot find it. `ui.KeyRectForTest(label)` returns
the rectangle of the key with that label on the page that is showing, relative to the keyboard node; add the
origin of the keyboard's bounds and tap there. Keys whose label is a glyph or changes with the layout have
names: `"space"`, `"shift"`, `"backspace"`, `"enter"`, `"dismiss"`, `"page"` and `"language"`. It reports false
while no keyboard is up. See [Testing](../../../concepts/testing/).

## Languages

The keyboard decides its layout from three answers. The most specific one wins:

| Answer | Who sets it | How long it lasts |
|---|---|---|
| The **default** | the deployment, in main, with `ui.SetKeyboardLanguages` | for the process; German unless set |
| The **hint** | the application, with `ui.SetKeyboardHint`, when a visitor chooses a language | until `ui.ResetKeyboard` or the next hint |
| The **choice** | the user, with the language key | with a hint, until the keyboard goes down; without one, until the reset, a new hint or the idle reset |

That fits a kiosk that one visitor after another uses. The visitor chooses a language at the start, the
application sets the hint, and every field of the visit starts with that layout. A visitor whose name has
letters of another language switches the layout for that field; when the keyboard goes down, the next field
starts in the language of the visit again. At the end of the visit, or after the application's own timeout, it
calls `ui.ResetKeyboard` and the next visitor finds the default:

```go
func main() {
	ui.SetOnScreenKeyboard(nil, true)
	ui.SetKeyboardLanguages(nil, ui.KeyboardLanguages{
		Default:   "de",
		Offer:     []string{"de", "en", "fr", "pl", "ru"},
		IdleReset: 2 * time.Minute,
	})
	// ...
}

// When the visitor chooses a language:
ui.SetKeyboardHint(app, "fr-FR")

// When the visit ends:
ui.ResetKeyboard(app)
```

`Default` and the hint take a BCP 47 tag or a locale such as `"pt_BR.UTF-8"`, and the keyboard picks the layout
that fits best: one for exactly that tag, else one for the same language (`"de-AT"` gets German), else one for
the keyboards of its countries (the Cyrillic languages get Russian, the languages of central Europe that type on
QWERTZ get German), else English. A hint only chooses among the offered layouts. `Offer` lists the layouts the
language key offers, in this order; nil offers all of them, and a single layout leaves the language key out.
`IdleReset` forgets the user's choice when the keyboard comes up after that long unused; it matters only without
a hint. `ui.KeyboardLanguage()` reports the tag of the layout in force. The [kiosk](../../../concepts/kiosks/)
sets the default from its language.

While several layouts are offered, the key with the globe next to `?123` opens a page that lists them by their
own names, and the space bar names the layout that shows. A long press on a letter opens its accents above it;
the finger slides to one and lifts to type it. A key with accents therefore types when the finger lifts, the
others when it touches.

| Layout | Tag | Letters | Long press |
|---|---|---|---|
| Deutsch | `de` | QWERTZ with ü, ö, ä, ß | a → ä · o → ö · u → ü · s → ß |
| English | `en` | QWERTY | none |
| Français | `fr` | AZERTY | a → à â æ · c → ç · e → é è ê ë · i → î ï · o → ô œ · u → ù û ü · y → ÿ |
| Español | `es` | QWERTY with ñ | a → á · e → é · i → í · o → ó · u → ú ü · n → ñ · ? → ¿ · ! → ¡ |
| Polski | `pl` | QWERTY | a → ą · c → ć · e → ę · l → ł · n → ń · o → ó · s → ś · z → ż ź |
| Română | `ro` | QWERTY | a → ă â · i → î · s → ș · t → ț |
| Русский | `ru` | ЙЦУКЕН | е → ё · ь → ъ |

**Your own layouts.** `ui.RegisterKeyboardLayout` adds a layout under a tag, or replaces one of gift's. It takes
the name of the language in itself and a function that returns the letters and the accents. The function runs
when the keyboard shows the layout, and the keyboard keeps only the layout it shows, so a registered layout
costs nothing until somebody uses it:

```go
func init() {
	ui.RegisterKeyboardLayout("tr", "Türkçe", func() ui.KeyboardLayout {
		return ui.KeyboardLayout{
			Letters: [3]string{"qwertyuıopğü", "asdfghjklşi", "zxcvbnmöç"},
			Accents: map[rune]string{'a': "â", 'u': "û"},
		}
	})
}
```

A row holds at most twelve letters. Shift gives the capital of each letter, and a letter without one, such as ß,
stays as it is. The digit row, the symbol page and the bottom row are the same for every layout.

## API

{{< api "KeyboardView" >}}

{{< api "KeyboardLanguages" >}}

{{< api "KeyboardLayout" >}}

{{< api-funcs pkg="ui" names="SetOnScreenKeyboard,OnScreenKeyboardEnabled,OnScreenKeyboardHeight,SetKeyboardLanguages,SetKeyboardHint,ResetKeyboard,KeyboardLanguage,RegisterKeyboardLayout,KeyRectForTest" >}}

## Related

- [Text Field](../../basic/text-field/): the field that asks for the keyboard
- [Window](../../layout/window/): where the keyboard goes, and `AvoidKeyboard`
- [ZStack](../../layout/zstack/): the overlay a window is made of
- [Modal](../modal/): a dialog next to the keyboard
- [Scroll View](../../layout/scroll-view/): the viewport that shrinks while the keyboard shows
- [Kiosks](../../../concepts/kiosks/): running gift on a touch panel
- [Input and Focus](../../../concepts/input-and-focus/): how the focus moves
- [Kitchen sink example](../../../examples/example-kitchensink/): a button that turns the keyboard on for every demo
