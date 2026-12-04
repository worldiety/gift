package ui

import (
	"sync/atomic"
	"time"

	"github.com/worldiety/gift"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/internal/text"
	"github.com/worldiety/gift/render"
	"github.com/worldiety/gift/ui/motion"
)

var keyboardType = gift.RegisterType("ui.OnScreenKeyboard")

// The on-screen keyboard of the project plan, section 19.
//
// # Why gift draws one at all
//
// The kiosk of section 1 — a Raspberry Pi behind a touchscreen, X11, no
// desktop — has no operating system keyboard that could be asked, and
// Ebitengine has no way to ask for one there. A touch application on that
// machine has no way to enter text unless the framework draws the keys itself.
// So it does.
//
// # And why it steps aside for the platform's
//
// Android and iOS do have a keyboard, a better one than this — the user's own
// layout, their language, prediction, dictation — and a backend that can raise
// it does, through [gift.TextInputClient] and [gift.App.ReplaceText]; see
// textinput.go in package gift. Both keyboards answer the same request,
// [gift.BuildContext.SoftKeyboardRequested], so the split is a matter of who
// answers it: while a backend reports that the system keyboard is up, with
// [gift.App.SetPlatformKeyboardActive], this view stays down and declares no
// obstruction, and the platform keeps the field visible. Where there is no
// system keyboard, or where a backend declines to hand a field to one, nothing
// reports it, and this view serves the request as it always has.
//
// A backend declines a field that is not a [gift.TextInputClient]: DateField
// and TimeField are not, so on a phone they keep this keyboard, and a mobile
// application places [OnScreenKeyboard] in its [Window] for them. TextField,
// SecureField, SearchField, TextArea and CodeEditor get the system keyboard.
// On a platform that reports a keyboard of its own with
// [gift.App.SetPlatformKeyboardAvailable] this view serves such a field
// without the kiosk switch, because the platform's report is the statement
// about the machine the switch would otherwise have to make.
//
// # Why it is not raised by the pointer kind
//
// This is the one constraint section 19 states in bold and it is worth
// repeating where the code is. Ebitengine's documentation for AppendTouchIDs
// says the function does nothing on desktops; backend/ebiten/input.go records
// the same thing. On Raspberry Pi OS under X11 a touchscreen enumerates as a
// mouse, so every event gift sees from a finger arrives as [gift.PointerMouse]
// with [gift.PointerTouch] never occurring. A keyboard gated on the pointer
// kind would therefore be dead on exactly the hardware it exists for, and
// would pop up on the developer's laptop where it is not wanted — both
// failures at once, from the same line. The gate is [SetOnScreenKeyboard], an
// explicit statement about the machine.

// onScreenKeyboard is the kiosk switch. It is one bit for the whole process,
// and it says that the machine has no hardware keyboard and no keyboard of its
// own: text fields ask for one, and gift draws it. A platform with a system
// keyboard says the same through [gift.App.SetPlatformKeyboardAvailable],
// which a backend sets, and needs no switch; see [softKeyboardWanted].
//
// # Why process wide, and why with the App
//
// "Is this program running on a touch kiosk with no hardware keyboard" is a
// property of the deployment, not of a field, not of a window and not of a
// call site. It is decided once, in main, by whoever built the image — the
// same place and the same kind of decision as [SetDefaultFont] and
// [SetClipboard], and for the same reason the plan gives for the theme: a
// per-field switch would have to be repeated on every field of every form,
// and the failure mode of forgetting it once is a field that cannot be typed
// into at all.
//
// It takes the [gift.App] for the reason [SetTheme] takes it: the views decide
// in Build whether there is a keyboard, so nothing changes on the screen until
// something rebuilds, and a caller who had to remember [gift.App.Invalidate]
// separately would have a switch that works only after the next unrelated
// interaction. A nil App is the ordinary case in main, before an App exists.
//
// It is an atomic rather than a plain bool because [SetTheme] set that
// precedent for a value that may legitimately be flipped while the program
// runs — a kiosk whose hardware keyboard was unplugged — and because the read
// is once per build of one view rather than anywhere in the frame path. It is
// deliberately less than the theme offers in one way: flipping it does not
// interpolate anything and does not preserve what somebody was typing.
var onScreenKeyboard atomic.Bool

// SetOnScreenKeyboard turns gift's own on-screen keyboard on or off for the
// whole process and asks app to rebuild, which is what makes the change
// visible. The default is off.
//
// Off is the default because a keyboard that appears on a developer's desktop
// whenever a field takes the focus is worse than no keyboard at all, and
// because gift cannot detect the kiosk: see [onScreenKeyboard] for why the
// pointer kind is not the evidence it looks like.
//
// With the switch on, a [TextFieldView] asks for the keyboard when it gains
// the focus and dismisses it when it loses it, and a [SecureField] shows the
// last character typed into it for a moment, as touch keyboards do. A backend
// that reports a system keyboard with [gift.App.SetPlatformKeyboardAvailable]
// has the same effect without the switch — Android and iOS with the
// Ebitengine backend — so an application that runs there and on a desktop
// leaves the switch off and gets the system keyboard on the phone and none on
// the desktop. The keyboard itself is a view the application places, once, at
// the top of its window:
//
//	ui.Window(
//	    form,
//	    ui.OnScreenKeyboard(),
//	).Align(geom.Bottom)
//
// The form is then laid out above the keyboard while it is showing; see
// [Overlay.AvoidKeyboard].
//
// An application that never places [OnScreenKeyboard] pays nothing for having
// the switch on beyond one bool per focus change.
//
// app may be nil, which sets the switch and repaints nothing; that is the call
// in main, next to [SetDefaultFont]. Calling it with a non nil app from a
// goroutine other than the UI one is a defect for the reason [SetTheme] gives:
// [gift.App.Invalidate] is not concurrency safe. Post it instead.
func SetOnScreenKeyboard(app *gift.App, on bool) {
	onScreenKeyboard.Store(on)
	if app != nil {
		app.Invalidate()
	}
}

// OnScreenKeyboardEnabled reports whether the switch of [SetOnScreenKeyboard]
// is on. It does not see a platform keyboard; see
// [gift.App.PlatformKeyboardAvailable].
func OnScreenKeyboardEnabled() bool { return onScreenKeyboard.Load() }

// softKeyboardWanted reports whether a text field that gains the focus asks
// for a keyboard: where the kiosk switch says gift draws one, or where the
// backend reported one of the platform's. Both are one load, so a desktop
// application that is neither pays that per focus change and no rebuild.
//
// It is asked only when a field gains the focus. A field that loses it takes
// the request back without asking, so that a request made before the backend
// withdrew its keyboard does not outlive the field; that costs one compare,
// because [gift.EventContext.RequestSoftKeyboard] does nothing when the
// request does not change. [keyboardOffered] is the same rule in a build.
func softKeyboardWanted(ctx *gift.EventContext) bool {
	return onScreenKeyboard.Load() || ctx.PlatformKeyboardAvailable()
}

// keyboardOffered is [softKeyboardWanted] read from inside a build: whether
// text typed here is typed on a screen, gift's drawn keyboard or a phone's.
func keyboardOffered(bc *gift.BuildContext) bool {
	return onScreenKeyboard.Load() || bc.PlatformKeyboardAvailable()
}

// OnScreenKeyboardHeight is how tall [OnScreenKeyboard] makes itself, in
// logical pixels, with its default padding and no [KeyboardView.Frame]. It is
// a constant of the metrics and does not depend on the window.
//
// It does not see the modifiers of any particular keyboard: one given its own
// [KeyboardView.Padding], [KeyboardView.PaddingInsets] or a fixed height with
// [KeyboardView.Frame] is a different height, and a form that reserves this
// number under it is off by the difference. The overlay's own avoidance has
// no such gap, because it uses the height the keyboard actually measured.
//
// A form inside a [Window] or [ZStack] that holds the keyboard does not need
// it: the overlay takes this much height away from the content by itself; see
// [Overlay.AvoidKeyboard]. It is exported for the compositions where that does
// not happen — avoidance turned off, or a keyboard wrapped in another
// container — where a form has to leave room under its last field itself; see
// [KeyboardView] for why a reveal alone cannot lift that field.
func OnScreenKeyboardHeight() float32 {
	return 2*kbPadding + kbRows*kbKeyHeight + (kbRows-1)*kbGap
}

// Metrics of the keyboard, in logical pixels. They are constants and not
// modifiers for the reason [CaretBlinkInterval] is one: a key has to be big
// enough for a fingertip, and how big that is, is a property of fingers.
//
// Forty four is the touch target both Apple and Google document, at forty four
// points and forty eight density independent pixels respectively; the value is
// in logical pixels here and the density transform of section 18 scales it
// with everything else.
const (
	kbKeyHeight  = float32(44)
	kbGap        = float32(6)
	kbPadding    = float32(8)
	kbKeyRadius  = float32(6)
	kbFontSize   = float32(18)
	kbRows       = 5
	kbLabelInset = float32(2)

	// kbDefaultWidth is how wide the keyboard makes itself when nothing
	// bounds it. A keyboard in an unbounded row is a mistake rather than a
	// layout, but a mistake that produced an infinite rectangle would fail
	// far away from its cause; see [defaultFieldWidth] for the same argument.
	kbDefaultWidth = float32(640)
)

// kbCmd is what pressing a key does beyond producing a character.
type kbCmd uint8

const (
	kbChar kbCmd = iota
	kbShift
	// kbFlip switches between the letters and the symbols.
	kbFlip
	kbKeyCode
	// kbDismiss puts the keyboard away; see [keyboardNode.press] and
	// [gift.EventContext.DismissSoftKeyboard].
	kbDismiss
	// kbLanguage opens the page that lists the layouts, and closes it.
	kbLanguage
	// kbPick shows the layout at [kbKey.arg] of the language page.
	kbPick
)

// kbKey is one drawn key.
//
// It carries both a rune and a [gift.Key] because the two channels of gift's
// input are genuinely different questions and a key is on one side or the
// other; see [gift.Key]. A letter is a character and has no position gift
// names. Backspace is a position and has no character.
type kbKey struct {
	label string
	// id names a key whose label is a glyph or changes with the layout, such
	// as "space", "shift", "language" or "backspace", for [KeyRectForTest].
	id  string
	r   rune
	key gift.Key
	cmd kbCmd
	// arg is the index of the layout a [kbPick] key shows.
	arg int16
	w   float32
}

// kbPage is one page of keys, row by row.
//
// # The geometry is the page's, and the layouts' pages share it
//
// A key is as wide as its units: a row that fills the width stretches its
// keys over it, and a row that does not keeps the width of a unit of the
// widest row and is centred, so that the letters of a short row line up with
// those above it. Lower and upper case are one geometry, which keeps shift a
// repaint; the symbol page has its own, computed in the same layout pass, so
// that switching to it is a repaint as well. Only the language page, which is
// built when it opens, asks for a layout.
type kbPage struct {
	rows [kbRows][]kbKey
	// fill says which rows stretch over the width.
	fill [kbRows]bool
	// units is the width, in units, of the widest row that does not fill.
	units float32
}

// kbPageKind is which page of a layout is showing.
type kbPageKind uint8

const (
	kbPageLetters kbPageKind = iota
	kbPageSymbols
	kbPageLanguages
)

// kbMaxKeys is the most keys a page holds: a digit row, three rows of at
// most [kbMaxLetters] letters with shift and backspace, and the bottom row.
const kbMaxKeys = 64

// kbChars turns a string into one unit wide character keys.
func kbChars(s string) []kbKey {
	out := make([]kbKey, 0, len(s))
	for _, r := range s {
		out = append(out, kbKey{label: string(r), r: r, w: 1})
	}
	return out
}

// keyboardState is the presentation state of the keyboard: which page is
// showing, whether shift is armed, which key is under the finger and what a
// long press opened.
//
// # Why it is a package variable
//
// Because there is one screen, one focus and therefore one keyboard in a
// process, and because this state has to survive a rebuild while being
// reachable from a view value the application constructs fresh in every build.
// The two mechanisms gift offers for surviving state are a component scope,
// which [OnScreenKeyboard] cannot use without losing its modifiers to the
// [gift.View] boundary of section 4, and a caller owned object like
// [TextEditor], which would make every application declare and thread a
// keyboard handle for something it never reads.
//
// The cost is stated rather than hidden: two [gift.App] instances in one
// process share this, so shift pressed in one would show in the other. The
// same is already true of [SetTheme], [SetDefaultFont] and [SetClipboard], and
// the plan's own note on t.Parallel and process wide state in section 13 is
// about exactly this family of values. It is reset whenever the keyboard is
// built hidden, so a test that finishes with the keyboard down leaves nothing
// behind.
var kbState keyboardState

type keyboardState struct {
	shift bool
	page  kbPageKind
	// pressed is the index of the key under the finger, or -1.
	pressed int
	// armed is the index of a pressed key whose character waits for the
	// release, or -1: a key with accents types when the finger lifts, so
	// that a long press can offer them instead.
	armed int
	// popup is the row of accents a long press opened.
	popup kbPopup
	// down is the key code injected on the press and not yet released. It is
	// remembered because the release has to name the same key, and because
	// gift's key repeat runs until it arrives; see
	// [gift.EventContext.KeyDown].
	down gift.Key
	// langs is the language page while it shows, and langTags the tags of
	// its keys; both go when it closes.
	langs    *kbPage
	langTags []string
}

// kbPopup is the row of accents above a key held down; see
// [keyboardNode.openPopup].
type kbPopup struct {
	open bool
	opts []kbOption
	// sel is the option under the finger.
	sel int
	// rect is the panel and cell the width of one option, in the local space
	// of the keyboard node.
	rect geom.Rect
	cell float32
}

// pageOf returns the page of lay that is showing.
func (s *keyboardState) pageOf(lay *kbLayout) *kbPage {
	switch s.page {
	case kbPageSymbols:
		return &lay.symbols
	case kbPageLanguages:
		if s.langs != nil {
			return s.langs
		}
	}
	if s.shift {
		return &lay.upper
	}
	return &lay.lower
}

// slot is the geometry of the page that is showing; see [keyboardNode.rects].
func (s *keyboardState) slot() int {
	if s.page == kbPageLanguages && s.langs != nil {
		return 2
	}
	if s.page == kbPageSymbols {
		return 1
	}
	return 0
}

// reset puts the keyboard back into its resting state. It runs when the
// keyboard is built hidden, so that the next field to take the focus gets a
// lower case letter page rather than whatever the previous one left armed.
func (s *keyboardState) reset() {
	s.shift, s.page, s.pressed, s.armed, s.down = false, kbPageLetters, -1, -1, gift.KeyOther
	s.popup, s.langs, s.langTags = kbPopup{}, nil, nil
}

func init() { kbState.reset() }

// kbSlideSpring moves the keyboard in and out: critically damped, so that it
// arrives without bouncing, in about the quarter second of iOS.
var kbSlideSpring = motion.Spring{Response: 280 * time.Millisecond, Damping: 1}

// keyboardSlide is where the keyboard is on its way in or out. It is process
// wide for the reason [kbState] is, and it belongs to the application whose
// build context owner is, so that a test that ends with the keyboard up does
// not leave one sliding away in the next.
//
// The slide is drawn and not laid out: the content makes room for the
// keyboard, and takes it back, at once, and the keyboard moves over it. A size
// that changed with the clock would lay the whole window out on every frame of
// the slide, and a layout must not depend on the clock; see
// [gift.LayoutContext.Now].
type keyboardSlide struct {
	owner *gift.BuildContext
	// shown is true from the build that shows the keyboard to the end of the
	// slide that takes it away, and leaving says that slide is under way.
	shown, leaving bool
	// from is the fraction the slide set off from and at the clock value it
	// did, which the first paint of the slide stamps; frac is the fraction of
	// the last paint. 0 is in place, 1 out of sight below it.
	from, frac float64
	at         time.Duration
	stamped    bool
	// bleed is how far the panel reached past the keyboard behind the
	// system bars on the last frame it was in place, and bleedSafe the safe
	// area of the window it was measured in; see [keyboardNode.panelBleed].
	bleed, bleedSafe geom.Insets
}

var kbSlide = keyboardSlide{frac: 1}

// toward sets the slide off towards out of sight or towards its place, from
// wherever the last frame showed it.
func (s *keyboardSlide) toward(leaving bool) {
	s.leaving, s.from, s.stamped = leaving, s.frac, false
}

// step returns the fraction of the slide at now and whether it is still under
// way, and ends a slide out.
func (s *keyboardSlide) step(now time.Duration) (frac float64, moving bool) {
	if !s.stamped {
		s.at, s.stamped = now, true
	}
	to := 0.0
	if s.leaving {
		to = 1
	}
	t := now - s.at
	if kbSlideSpring.Settled(t, s.from, to, 0, 0.002) {
		s.frac = to
		if s.leaving {
			s.shown, s.leaving = false, false
		}
		return to, false
	}
	s.frac, _ = kbSlideSpring.At(t, s.from, to, 0)
	return s.frac, true
}

// KeyboardView is gift's own on-screen keyboard. It is created by
// [OnScreenKeyboard]; the zero value is not useful.
//
// # What it is
//
// A layout per language, German by default, with a digit row, a symbol page,
// shift, space, backspace, enter and a key that puts the keyboard away. Where
// more than one layout is offered, a language key with a globe opens a page
// that lists them, and the space bar names the one that shows; which layout a
// field starts with is the deployment's default, the application's hint for
// the visit or the user's own choice, see keyboard_lang.go and
// [SetKeyboardHint]. A long press on a letter opens the accents its layout
// has for it. It is one node: some fifty keys are fifty rectangles this view
// draws and hit tests itself, not fifty child views. That is a deliberate departure from how
// the rest of this package composes, and the reason is in the numbers — see
// [keyboardNode] — but the short version is that a keyboard is a grid of
// identical cells with no independent state, which is the one shape where a
// subtree per cell buys nothing and costs a build, a layout and a paint per
// cell.
//
// It draws nothing, occupies nothing and allocates nothing unless a keyboard
// can be asked for (the kiosk switch, or a platform keyboard reported with
// [gift.App.SetPlatformKeyboardAvailable]) *and* a field has asked for it
// *and* no platform keyboard serves that request; see [SetOnScreenKeyboard],
// [gift.EventContext.RequestSoftKeyboard] and
// [gift.App.SetPlatformKeyboardActive].
//
// # What it deliberately is not
//
// It is not an IME. Section 14 excludes CJK composition, a preedit string and
// a candidate window, and none of the layouts needs them: every key, and
// every accent a long press offers, produces one finished character, exactly
// as a physical keyboard does.
//
// The accents of a long press are drawn by this node, over the keys above the
// one held down and inside its own bounds, and follow the finger until it
// lifts. They are not a floating surface with dismissal rules of its own: the
// release that ends the press closes them.
//
// There is no arrow key, no tab and no modifier other than shift. A caret is
// placed by touching the text, which [TextFieldView] already supports, and a
// kiosk form is walked with the fingers rather than with tab.
//
// # Keeping the field clear of it
//
// The overlay does most of it. A [ZStack] — and so a [Window] — that has this
// view as a direct child lays the other children out in the part of the box
// the keyboard leaves free while it is showing; see [Overlay.AvoidKeyboard].
// The viewport of a scrolling form really is shorter then, so the ordinary
// reveal of [gift.App.ScrollIntoView] is exact, a field in the last row of a
// form can be lifted like any other, and a button pinned to the bottom of the
// screen sits on top of the keys instead of under them. It is the composition
// of a column,
//
//	ui.VStack(ui.VScroll(form).Flex(1), ui.OnScreenKeyboard())
//
// without having to restructure the application around the keyboard, and the
// column still works unchanged: the keyboard takes the height it needs and
// there is nothing for it to cover.
//
// Section 19 names [gift.App.ScrollIntoView] as the mechanism, and it is still
// the one that moves the field. The field asks to be revealed from its own
// focus handler, before the keyboard was built; gift re-runs the reveal on the
// frame after the keyboard appeared, when the layout has already shrunk the
// content, which is the order that makes the second reveal see the final
// viewport.
//
// # The system bars
//
// In a [Window] that fills a phone's screen the keyboard is laid out like the
// rest of the content, inside the safe area of [gift.App.SetSafeArea]: its
// lowest row of keys sits above the navigation bar, where a finger can reach
// it without starting the home gesture. Its panel does not stop there. The
// background is painted on down to the edge of the window behind the
// navigation bar, and, on a phone turned on its side, out to the side edges
// behind the cutout and the side bar, so the keyboard reads as one surface
// that rises from the bottom of the device and not as a slab floating above
// a strip of page. [TabBar] and [NavigationStack] paint their bars the same
// way, and a bar of an application's own asks for it with
// [Stack.BleedSafeArea].
//
// It is paint and nothing else. The keyboard's size, the rectangles of its
// keys, the area a tap lands in and the rectangle it declares as its
// obstruction are what layout made them; a tap on the part of the panel that
// lies behind the navigation bar belongs to the system, and a reveal keeps a
// field clear of the keys and not of the bar under them, which the content
// does not reach in the first place. The border keeps the bounds, as it does
// on every bleeding view. A keyboard given a [KeyboardView.CornerRadius] does
// not bleed, because no rounded background does; see [Stack.BleedSafeArea].
//
// The panel only bleeds where the keyboard lies on the edge of the safe area.
// A keyboard in the middle of a screen, inside a container that does not reach
// the bottom, or in a window without a safe area — a desktop, a kiosk without
// a configured bezel — paints its bounds as it always has.
//
// # The obstruction, for the compositions that overlap
//
// This view also declares [gift.Element.Obstructs], so a reveal aims at the
// part of a scroll container the keyboard is not sitting on. With avoidance on
// that never changes anything — the viewport ends where the keyboard begins —
// and it is there for the two compositions in which the keyboard does cover
// the content: [Overlay.AvoidKeyboard] turned off, and a keyboard wrapped in
// another container, which the overlay cannot recognise.
//
// Those keep the limit the obstruction has always had, and it is arithmetic:
// **a container can only lift the field by as much as it can still scroll**,
// and it can only scroll while there is content left below. A field that is
// the last row of a form stays at the bottom of the viewport with the keyboard
// over it, unless the form leaves room under it:
//
//	ui.VScroll(form.PaddingInsets(geom.Insets{Bottom: ui.OnScreenKeyboardHeight()}))
type KeyboardView struct {
	base
	font Font
	size float32

	fg, keyFace, keyPressed, keyAccent    Color
	hasFG, hasFace, hasPressed, hasAccent bool
}

// OnScreenKeyboard returns the keyboard view. Place it once, on top of
// everything else, as a direct child of the [Window] and align it to the
// bottom:
//
//	ui.Window(form, ui.OnScreenKeyboard()).Align(geom.Bottom)
//
// The alignment is the [Overlay]'s and applies to every child. A form that
// fills the window cannot be moved by it; one that does not is aligned to the
// bottom of the space above the keyboard while the keyboard is showing, which
// is where it has to be to stay in view. See [Overlay.AvoidKeyboard] for how
// the content makes room.
func OnScreenKeyboard() KeyboardView { return KeyboardView{} }

// ViewType implements gift.View.
func (v KeyboardView) ViewType() gift.TypeID { return keyboardType }

// Build implements gift.View.
//
// It has two shapes. When the keyboard is not showing it returns a node with
// no painter, no interactor and a layouter that reports a zero size — one
// scene node that costs a zero returning call per layout pass and nothing
// else. When it is showing it allocates the one [keyboardNode] and resolves
// every colour, which is the rule of this package and the reason the frame
// path never consults a theme.
//
// The conditions are read in the cheap order on purpose: the kiosk switch is
// one atomic load and is false in every application that is not a kiosk, so an
// application that never turns it on never reaches the other questions, unless
// a backend reported a platform keyboard, which serves what it can and leaves
// this view the fields it cannot serve; see the type's documentation. The
// last one is whether a platform keyboard already serves the request; see
// [gift.App.SetPlatformKeyboardActive]. A system keyboard that comes up while
// this one is showing sends it away the way a blur does — sliding, with the
// room given back at once — so that two keyboards are never on the screen
// together.
func (v KeyboardView) Build(bc *gift.BuildContext) gift.Element {
	if kbSlide.owner != bc {
		kbSlide = keyboardSlide{owner: bc, frac: 1}
	}
	leaving := false
	asked := keyboardOffered(bc)
	if !asked || !bc.SoftKeyboardRequested() || bc.PlatformKeyboardActive() {
		if !kbSlide.shown {
			kbState.reset()
			kbLive = nil
			return gift.Element{Key: v.key, Flex: v.flex, Layouter: kbHidden{}}
		}
		// Up until now: it slides away, over the content that has its room
		// back already, and takes no more keys.
		if !kbSlide.leaving {
			kbSlide.toward(true)
			kbState.reset()
		}
		leaving = true
	} else if !kbSlide.shown || kbSlide.leaving {
		if !kbSlide.shown {
			// Up after it was away: with a hint the layout the user picked
			// for the last field ends here; see keyboard_lang.go.
			kbLang.reopen()
		}
		kbSlide.shown = true
		kbSlide.toward(false)
	}

	size := v.size
	if size <= 0 {
		size = kbFontSize
	}
	st := v.style.resolved()
	if !v.style.isSet(bitBackground) {
		st.background = ResolveColor(ColorSurface)
	}
	if !v.style.isSet(bitBorder) {
		st.border = resolveBorder(Border{Width: 1, Color: ColorSeparator})
	}
	// The panel reaches the edge of the window behind the navigation bar of
	// a phone, and behind the cutout and the side bar of one on its side;
	// see "The system bars" on [KeyboardView]. It is set on the resolved
	// style and not on the view, because nothing about it is the caller's to
	// change: a keyboard that stopped short of the edge it is drawn against
	// is a defect, not a look.
	st.bleed = kbBleed

	n := &keyboardNode{
		fr:   v.frame,
		st:   st,
		pad:  geom.InsetsAll(kbPadding),
		st8:  &kbState,
		req:  text.Request{Font: resolveFont(v.font), Size: size, MaxWidth: geom.Unbounded()},
		face: ResolveColor(ColorControl),
		safe: bc.SafeArea(),
	}
	if v.hasPadding() {
		n.pad = v.pad
	}
	n.fg = ResolveColor(ColorLabel)
	if v.hasFG {
		n.fg = ResolveColor(v.fg)
	}
	if v.hasFace {
		n.face = ResolveColor(v.keyFace)
	}
	n.pressed = ResolveColor(ColorControlPressed)
	if v.hasPressed {
		n.pressed = ResolveColor(v.keyPressed)
	}
	n.accent = ResolveColor(ColorAccent)
	if v.hasAccent {
		n.accent = ResolveColor(v.keyAccent)
	}
	n.onAccent = ResolveColor(ColorOnAccent)
	n.keyBorder = resolveBorder(Border{Width: 1, Color: ColorSeparator})

	if leaving {
		n.leaving = true
		return gift.Element{Key: v.key, Flex: v.flex, Layouter: n, Painter: n}
	}
	return gift.Element{
		Key:      v.key,
		Flex:     v.flex,
		Layouter: n,
		Painter:  n,
		Label:    "on-screen keyboard",
		// An interactor, and deliberately not a focusable one. A key that
		// took the focus would take it away from the field it is typing into,
		// which is the classic defect of every on-screen keyboard: the first
		// tap on a letter blurs the field, the field's caret goes away, and
		// the character arrives nowhere. gift only moves the focus on a press
		// when the node asks for it or when the press hit nothing at all, so
		// declining both is the whole defence. See
		// [TestTappingAKeyDoesNotStealTheFocusFromTheField].
		Interactor: n,
		Focusable:  false,
		// The other half of declining the focus: gift blurs on a press that
		// lands on a node that cannot be focused — see [gift.App.PointerDown]
		// — which without this would make the first tap on a letter key blur
		// the field, withdraw this keyboard and deliver the character to
		// nobody. See [gift.Element.PreservesFocus].
		PreservesFocus: true,
		// The reason this exists at all; see [gift.Element.Obstructs].
		Obstructs: true,
		Clip:      true,
	}
}

// hasPadding reports whether the caller set a padding. The style bits do not
// cover padding, so this reads the value the way the rest of the package does.
func (v KeyboardView) hasPadding() bool { return !v.pad.IsZero() }

// kbHidden is the layouter of a keyboard that is not showing: zero size, no
// children, no allocation. It is a value type, so the element above boxes a
// zero sized struct into the interface and the compiler uses a shared address
// for it rather than allocating.
type kbHidden struct{}

// Layout implements gift.Layouter.
//
// It clears [kbLive], which is the other half of setting it in
// [keyboardNode.Layout]. Without this, [KeyRectForTest] kept answering with the
// geometry of the last keyboard that was on screen after the keyboard had gone
// away: a user's kiosk test would tap a believable point, hit the form behind
// it, and get no input and no diagnosis. A nil store per frame is not an
// allocation and the keyboard is not on the frame path when it is hidden
// anyway; the alternative, clearing it in [KeyboardView.Build], would miss the
// case where nothing rebuilds after the keyboard goes down.
func (kbHidden) Layout(ctx *gift.LayoutContext, c geom.Constraints) geom.Size {
	kbLive = nil
	ctx.ReportOverflow(geom.Size{})
	return c.Constrain(geom.Size{})
}

// keyboardNode is the retained half of a [KeyboardView]: layouter, painter and
// interactor in one object, allocated once per build like every other node in
// this package.
//
// # Why the keys are not child views
//
// Because some fifty of them are. The composed spelling — a VStack of HStacks
// of Buttons — is five rows times up to eleven buttons, each of which is a
// scene node with a node payload, a layouter, a painter, an interactor, an
// element and a label view under it; call it a hundred and forty scene nodes
// and a hundred and forty heap objects per build, five nested layout passes
// over them, and a paint that walks the same tree. Against that, this object
// is one allocation, one layout that fills fixed arrays of rectangles, and a
// paint that emits its operations in one loop.
//
// It is worth being clear about what is given up. A key cannot be styled
// individually, cannot be a [gift.Component], and does not appear in
// gifttest's tree — a test aims at a key by asking this node where it is, not
// by selecting it. That is an acceptable trade for a widget whose cells are
// interchangeable by construction and a bad one for anything else, which is
// why the rest of this package composes and this does not.
type keyboardNode struct {
	fr  frameSpec
	st  styleSpec
	pad geom.Insets

	// st8 is the shared [keyboardState]. It is a pointer rather than the
	// value so that this node, which is replaced on every rebuild, does not
	// carry a stale copy of which page is showing.
	st8 *keyboardState

	// lay is the layout the last layout pass found in force; see
	// [keyboardLanguage.current].
	lay *kbLayout

	req text.Request

	fg, face, pressed, accent, onAccent Color
	keyBorder                           Border

	// rects is the geometry of the last layout, in local space: the letter
	// pages in slot 0, the symbol page in 1 and the language page, while it
	// shows, in 2. Fixed size arrays and not slices, because a page holds at
	// most [kbMaxKeys] keys, so the layout writes into the node and allocates
	// nothing.
	rects [3][kbMaxKeys]geom.Rect

	// h is the height of the keyboard, and leaving says that it is sliding
	// away: it then lays out at no height and draws itself above its bounds;
	// see [keyboardSlide].
	w, h    float32
	leaving bool

	// safe is the safe area of the window this node was built for, which
	// tells the way out whether the bleed remembered in [kbSlide] is still
	// the window's; see [keyboardNode.panelBleed].
	safe geom.Insets
}

// kbLive is the keyboard node of the most recent layout pass, or nil.
//
// It exists for [KeyRectForTest] and for nothing else: a key is not a node, so
// a test has no other way to find out where one is. It is a package variable
// for the reason [kbState] is one — there is one keyboard in a process — and
// it is deliberately not read by anything in the frame path.
var kbLive *keyboardNode

// --- layout -----------------------------------------------------------------

// Layout makes the keyboard as wide as it is allowed to be and exactly as tall
// as five rows of keys.
//
// The height is a constant of the metrics and not a share of the window: a key
// has to be a fingertip tall, and a keyboard that grew with the screen would
// make the keys enormous on the 1080p kiosk of section 1 and the form above it
// unusable. The width is greedy on a bounded axis like [BoxView], which is
// what puts the keys edge to edge across the window.
//
// The rectangles are computed here and nowhere else, for the letter pages and
// the symbol page at once, which is what makes a press, a shift and a page
// switch pure repaints. The layout in force is decided here as well, and
// built if it is not the one in memory; see keyboard_lang.go.
func (n *keyboardNode) Layout(ctx *gift.LayoutContext, c geom.Constraints) geom.Size {
	cc := n.fr.apply(c)
	w := cc.Max.W
	if !isFinite(w) {
		w = kbDefaultWidth
	}
	h := n.pad.Vertical() + kbRows*kbKeyHeight + (kbRows-1)*kbGap
	size := cc.Constrain(geom.Sz(w, h))
	n.w, n.h = size.W, size.H

	if !n.leaving {
		n.lay = kbLang.current(ctx.Now())
	} else {
		n.lay = kbLang.layout()
	}
	kbLive = n
	if n.leaving {
		// Its keys are not on the screen any more as far as anybody asks.
		kbLive = nil
	}
	inner := geom.Rc(n.pad.Left, n.pad.Top, size.W-n.pad.Right, size.H-n.pad.Bottom)
	n.place(0, &n.lay.lower, inner)
	n.place(1, &n.lay.symbols, inner)
	if n.st8.langs != nil {
		n.place(2, n.st8.langs, inner)
	}
	// A keyboard has no children and asks for nothing it was not offered, so
	// it cannot overflow in the sense of section 7.
	ctx.ReportOverflow(geom.Size{})
	if n.leaving {
		return geom.Sz(size.W, 0)
	}
	return size
}

// place computes the rectangles of page p into slot; see [kbPage] for how
// wide a key is.
func (n *keyboardNode) place(slot int, p *kbPage, inner geom.Rect) {
	y := inner.Min.Y
	i := 0
	for r := range kbRows {
		row := p.rows[r]
		var total float32
		for k := range row {
			total += row[k].w
		}
		units := total
		if !p.fill[r] && p.units > total {
			units = p.units
		}
		// A unit is a key and the gap after it, so that a key two units wide
		// is as wide as two keys and the gap between them.
		unit := (inner.Width() + kbGap) / max(units, 1)
		x := inner.Min.X + (inner.Width()-(total*unit-kbGap))/2
		for k := range row {
			kw := row[k].w*unit - kbGap
			n.rects[slot][i] = geom.Rc(x, y, x+kw, y+kbKeyHeight)
			x += kw + kbGap
			i++
		}
		y += kbKeyHeight + kbGap
	}
}

// --- paint -------------------------------------------------------------------

// Paint draws the panel and then the keys, in the order of section 8, moved
// down by the part of the slide in or out still to go.
func (n *keyboardNode) Paint(ctx *gift.PaintContext) {
	frac, moving := kbSlide.step(ctx.Now())
	if moving {
		ctx.Animate(100 * time.Millisecond)
	} else if n.leaving {
		return
	}
	if n.leaving {
		// The keyboard was in use until it went; see
		// [KeyboardLanguages.IdleReset].
		kbLang.touch(ctx.Now())
	}
	b := ctx.Bounds()
	if n.leaving {
		// Laid out at no height on the bottom edge: its place is above.
		b.Min.Y -= n.h
	}
	b.Max.Y = b.Min.Y + n.h
	dy := float32(frac) * n.h
	// The panel's bleed is decided before the slide moves the picture, and
	// a panel that bleeds is painted outside the slide's transform, moved
	// by hand, which is the same picture; see [keyboardNode.panelBleed].
	in := n.panelBleed(ctx)
	if in != (geom.Insets{}) {
		n.paintPanel(ctx, b.Translate(geom.Pt(0, dy)), in)
	}
	if dy != 0 {
		ctx.PushTransform(geom.Translate(geom.Pt(0, dy)))
		defer ctx.PopTransform()
	}
	if in == (geom.Insets{}) {
		paintBackground(ctx, n.st, b)
	}
	n.paintKeys(ctx, b)
	n.paintPopup(ctx, b)
	paintBorder(ctx, n.st, b)
}

// kbBleed is the set of edges at which the panel of the keyboard reaches past
// the safe area: the bottom it sits on, and the sides it spans. Never the top,
// where its neighbour is the content.
const kbBleed = EdgesLeft | EdgesRight | EdgesBottom

// panelBleed returns how far, per edge, the panel reaches past the bounds of
// the keyboard behind the system bars on this frame, and zero when it does
// not.
//
// It is asked before the slide's transform is pushed, and it is not left to
// [paintBackground], for two reasons.
//
// The first is the slide. [gift.PaintContext.SafeAreaBleed] decides from
// where the node *appears*: its layout bounds through the transform that is
// active when it is asked. Under the translation of a slide the keyboard
// appears below the safe bottom by however far it still has to go, so asked
// there it would bleed on no frame of the slide but the last, and the strip
// behind the navigation bar would show the page under a keyboard rising over
// it and fill in one frame after the keyboard arrived. Asked before the
// translation, the node is where layout put it, on the safe bottom.
//
// The second is the way out. A keyboard sliding away is laid out at no height
// on the bottom edge — see [keyboardSlide] — and an empty rectangle has no
// place in device space for SafeAreaBleed to compare with the safe area, so
// it answers zero for it. The keyboard has to remember instead: every frame
// it is in place it keeps the answer in [kbSlide], with the safe area it was
// given for, and the way out reuses it as long as the window's safe area is
// still the one it was taken in. A rotation during the slide out — the one
// change that could make it wrong — rebuilds, and then the panel paints its
// bounds for the rest of a quarter second rather than a bleed that may be on
// the wrong side.
//
// Zero, which is every window without a safe area, sends Paint down exactly
// the path it always took: the same operations in the same transform.
func (n *keyboardNode) panelBleed(ctx *gift.PaintContext) geom.Insets {
	if n.st.bleed == 0 || n.st.radius > 0 {
		return geom.Insets{}
	}
	if n.leaving {
		if kbSlide.bleedSafe != n.safe {
			return geom.Insets{}
		}
		return kbSlide.bleed
	}
	in := n.st.bleed.of(ctx.SafeAreaBleed())
	kbSlide.bleed, kbSlide.bleedSafe = in, n.safe
	return in
}

// paintPanel is [paintBackground] for a panel that bleeds by in: the shadow
// on the bounds b, which outline the keyboard, and the fill and the glass on b
// grown by in, which reach the edge of the window. The rectangle is final,
// so the style's own bleed is not consulted again.
func (n *keyboardNode) paintPanel(ctx *gift.PaintContext, b geom.Rect, in geom.Insets) {
	st := n.st
	st.bleed = 0
	// Always delegated, never gated here: paintBackground asserts the shadow
	// resolved before its own visibility gate, and an unresolved shadow would
	// read as invisible to a gate in front of it.
	sh := st
	sh.background, sh.grad, sh.material = Color{}, false, render.Material{}
	paintBackground(ctx, sh, b)
	st.shadow = Shadow{}
	paintBackground(ctx, st, b.Outset(in))
}

// paintKeys draws the key faces and their labels of the page that is showing.
//
// The four assertions are the first four statements, in front of every
// visibility gate below them, for the reason [assertResolved] gives and for
// the reason [textFieldNode.paintContent] spells out: an unresolved semantic
// colour is transparent, so each gate would silently drop its operation and
// the keyboard would lay out, hit test and repaint perfectly while drawing
// nothing at all. A fifth colour gated in here belongs in the hand written
// table of TestEveryVisibilityGateIsGuarded; TestTheGateInventoryIsComplete
// notices a new *function* and would not notice a fifth gate in this one.
func (n *keyboardNode) paintKeys(ctx *gift.PaintContext, b geom.Rect) {
	assertResolved(n.face, "the key face of an OnScreenKeyboard")
	assertResolved(n.pressed, "the pressed key face of an OnScreenKeyboard")
	assertResolved(n.accent, "the armed shift colour of an OnScreenKeyboard")
	assertResolved(n.fg, "the key label colour of an OnScreenKeyboard")
	assertResolvedBorder(n.keyBorder, "the key border colour of an OnScreenKeyboard")

	page := n.st8.pageOf(n.lay)
	rects := &n.rects[n.st8.slot()]
	i := 0
	for r := range kbRows {
		row := page.rows[r]
		for k := range row {
			key := &row[k]
			rc := rects[i].Translate(b.Min)
			fill, label := n.face, n.fg
			switch {
			case i == n.st8.pressed:
				fill = n.pressed
			case key.cmd == kbShift && n.st8.shift,
				key.cmd == kbLanguage && n.st8.page == kbPageLanguages,
				key.cmd == kbPick && key.id == n.lay.tag:
				fill, label = n.accent, n.onAccent
			}
			if !fill.IsTransparent() {
				ctx.Add(render.Op{
					Kind:         render.OpFillRoundRect,
					Bounds:       rc,
					Color:        fill,
					CornerRadius: kbKeyRadius,
				})
			}
			if n.keyBorder.IsVisible() {
				ctx.Add(render.Op{
					Kind:         render.OpStrokeRoundRect,
					Bounds:       rc,
					Color:        n.keyBorder.Color,
					CornerRadius: kbKeyRadius,
					StrokeWidth:  n.keyBorder.Width,
				})
			}
			if !label.IsTransparent() {
				if key.cmd == kbLanguage {
					paintGlobe(ctx, rc, label)
				} else {
					n.paintLabel(ctx, rc, key.label, label)
				}
			}
			i++
		}
	}
}

// paintGlobe draws the globe of the language key, the symbol both mobile
// platforms put there: a circle, a meridian and the equator, from the same
// operations as the keys, so that the keyboard needs no icon and no glyph a
// font may lack.
func paintGlobe(ctx *gift.PaintContext, rc geom.Rect, c Color) {
	d := min(rc.Height()*0.42, rc.Width()*0.6)
	cx, cy := (rc.Min.X+rc.Max.X)/2, (rc.Min.Y+rc.Max.Y)/2
	const sw = float32(1.5)
	ctx.Add(render.Op{
		Kind:         render.OpStrokeRoundRect,
		Bounds:       geom.Rc(cx-d/2, cy-d/2, cx+d/2, cy+d/2),
		Color:        c,
		CornerRadius: d / 2,
		StrokeWidth:  sw,
	})
	m := d * 0.45
	ctx.Add(render.Op{
		Kind:         render.OpStrokeRoundRect,
		Bounds:       geom.Rc(cx-m/2, cy-d/2, cx+m/2, cy+d/2),
		Color:        c,
		CornerRadius: m / 2,
		StrokeWidth:  sw,
	})
	ctx.Add(render.Op{Kind: render.OpFillRect, Bounds: geom.Rc(cx-d/2, cy-sw/2, cx+d/2, cy+sw/2), Color: c})
}

// paintPopup draws the row of accents a long press opened, over the keys
// above the one held down, with the option under the finger in the accent
// colour.
func (n *keyboardNode) paintPopup(ctx *gift.PaintContext, b geom.Rect) {
	p := &n.st8.popup
	if !p.open {
		return
	}
	assertResolved(n.face, "the key face of an OnScreenKeyboard")
	assertResolved(n.accent, "the armed shift colour of an OnScreenKeyboard")
	assertResolved(n.fg, "the key label colour of an OnScreenKeyboard")
	assertResolvedBorder(n.keyBorder, "the key border colour of an OnScreenKeyboard")

	panel := p.rect.Translate(b.Min)
	if !n.face.IsTransparent() {
		ctx.Add(render.Op{Kind: render.OpFillRoundRect, Bounds: panel, Color: n.face, CornerRadius: kbKeyRadius + kbPopupPad})
	}
	if n.keyBorder.IsVisible() {
		ctx.Add(render.Op{
			Kind:         render.OpStrokeRoundRect,
			Bounds:       panel,
			Color:        n.keyBorder.Color,
			CornerRadius: kbKeyRadius + kbPopupPad,
			StrokeWidth:  n.keyBorder.Width,
		})
	}
	for i := range p.opts {
		rc := p.cellRect(i).Translate(b.Min)
		label := n.fg
		if i == p.sel {
			if !n.accent.IsTransparent() {
				ctx.Add(render.Op{Kind: render.OpFillRoundRect, Bounds: rc, Color: n.accent, CornerRadius: kbKeyRadius})
			}
			label = n.onAccent
		}
		if !label.IsTransparent() {
			n.paintLabel(ctx, rc, p.opts[i].label, label)
		}
	}
}

// kbPopupPad is the margin of the row of accents around its options.
const kbPopupPad = float32(4)

// cellRect is the rectangle of option i, in the local space of the keyboard.
func (p *kbPopup) cellRect(i int) geom.Rect {
	x := p.rect.Min.X + kbPopupPad + float32(i)*p.cell
	y := p.rect.Min.Y + kbPopupPad
	return geom.Rc(x, y, x+p.cell, y+kbKeyHeight)
}

// paintLabel centres one label in its key.
//
// The shaping request is the node's own with the text swapped in, so every
// label after the first frame is a cache hit in internal/text and allocates
// nothing; see [textFieldNode.para] for the same argument at greater length.
func (n *keyboardNode) paintLabel(ctx *gift.PaintContext, rc geom.Rect, label string, fg Color) {
	req := n.req
	req.Text = label
	p := text.Default().Layout(req)
	if len(p.Lines) == 0 {
		return
	}
	ln := &p.Lines[0]
	x := roundf(rc.Min.X + (rc.Width()-p.Size.W)/2)
	baseline := roundf(rc.Min.Y + (rc.Height()-p.Size.H)/2 + ln.Baseline)

	first := ctx.GlyphsLen()
	for ri := range ln.Runs {
		run := &ln.Runs[ri]
		id := render.FontID(run.Font.ID())
		for gi := range run.Glyphs {
			g := &run.Glyphs[gi]
			ctx.AppendGlyph(render.Glyph{
				Font: id,
				ID:   render.GlyphID(g.ID),
				Size: run.Size,
				X:    x + g.X,
				Y:    baseline + g.Y,
			})
		}
	}
	if count := ctx.GlyphsLen() - first; count > 0 {
		ctx.Add(render.Op{
			Kind:       render.OpGlyphs,
			Bounds:     rc.Inset(geom.InsetsAll(-kbLabelInset)),
			Color:      fg,
			Glyphs:     first,
			GlyphCount: count,
		})
	}
}

// --- input -------------------------------------------------------------------

// HandleEvent implements gift.Interactor.
//
// # A virtual press is a real press
//
// Nothing here knows what a text field is. A character key calls
// [gift.EventContext.TypeRune] and a command key calls
// [gift.EventContext.KeyDown] and [gift.EventContext.KeyUp], which are the
// same three entry points backend/ebiten calls for a physical keyboard. The
// event is built by gift, delivered to whatever holds the focus and bubbled
// up its ancestors exactly like any other, so no widget can distinguish the
// two and none of them needs a second code path. That is the whole design and
// it is why the test for it asserts on the *field's value*: there is no signal
// to assert on.
//
// A command key sends its press on pointer down and its release on pointer up,
// which is faithful in a way that matters: gift's own key repeat is armed by
// the press and disarmed by the release, so a finger resting on the drawn
// backspace deletes at [gift.KeyRepeatInterval] with no timer in this file.
//
// # Accents
//
// A character key types on the press, unless its layout has accents for it.
// Such a key types on the release instead, because until then the finger may
// still become a long press: [gift.EventLongPress] opens the row of accents
// above the key, the finger slides along it, and the release types the
// option under it. A release before the long press types the key itself.
//
// # Every event is consumed
//
// Including the ones this returns no action for. A keyboard is an opaque
// surface: a press that fell through it would reach whatever the form has
// underneath, and the gap between two keys would be a hole into the
// application.
func (n *keyboardNode) HandleEvent(ctx *gift.EventContext, e gift.Event) bool {
	switch e.Kind {
	case gift.EventPointerDown:
		// Deliberately no ctx.RequestFocus. See [KeyboardView.Build].
		kbLang.touch(ctx.Now())
		i := n.keyAt(ctx, e.Pos)
		n.st8.pressed, n.st8.armed, n.st8.popup = i, -1, kbPopup{}
		ctx.Repaint()
		if i >= 0 {
			k := n.keyOf(i)
			if n.accentsOf(k) != nil {
				n.st8.armed = i
			} else {
				n.press(ctx, k)
			}
		}
		return true

	case gift.EventLongPress:
		if i := n.st8.armed; i >= 0 && !n.st8.popup.open {
			n.openPopup(i, n.accentsOf(n.keyOf(i)))
			ctx.Repaint()
		}
		return true

	case gift.EventPointerUp:
		if p := &n.st8.popup; p.open {
			n.typeRune(ctx, p.opts[p.sel].r)
		} else if i := n.st8.armed; i >= 0 {
			n.press(ctx, n.keyOf(i))
		}
		n.release(ctx)
		return true

	case gift.EventPointerCancel:
		n.release(ctx)
		return true

	case gift.EventPointerMove:
		// Consumed so that a finger that slides over the keys does not reach
		// a scroll container underneath and drag the form out from under it.
		// The key under the finger is *not* re-armed: a keyboard types on the
		// press, and a slide that retargeted would type a whole row. Only the
		// row of accents follows the finger.
		if p := &n.st8.popup; p.open {
			if s := n.optionAt(ctx, e.Pos); s != p.sel {
				p.sel = s
				ctx.Repaint()
			}
		}
		return true
	}
	return false
}

// release ends a press: the key is up, the row of accents closes and a key
// code pressed with it is released.
func (n *keyboardNode) release(ctx *gift.EventContext) {
	n.st8.pressed, n.st8.armed, n.st8.popup = -1, -1, kbPopup{}
	ctx.Repaint()
	if n.st8.down != gift.KeyOther {
		ctx.KeyUp(n.st8.down, 0)
		n.st8.down = gift.KeyOther
	}
}

// press performs one key.
func (n *keyboardNode) press(ctx *gift.EventContext, k kbKey) {
	switch k.cmd {
	case kbShift:
		n.st8.shift = !n.st8.shift
		return
	case kbFlip:
		// Shift is dropped with the page. It applies to letters and the
		// symbol page has none, so a shift that survived the round trip would
		// be an invisible mode. From the language page it leads back to the
		// letters.
		if n.st8.page == kbPageLetters {
			n.st8.page = kbPageSymbols
		} else {
			n.st8.page = kbPageLetters
		}
		n.st8.shift = false
		n.closeLanguages()
		return
	case kbLanguage:
		n.st8.shift = false
		if n.st8.page == kbPageLanguages {
			n.st8.page = kbPageLetters
			n.closeLanguages()
			return
		}
		// Built now and dropped when it closes; its geometry is the one page
		// the layout pass does not have yet.
		n.st8.langs, n.st8.langTags = buildLanguagePage(n.lay, kbLang.offered())
		n.st8.page = kbPageLanguages
		ctx.RequestLayout()
		return
	case kbPick:
		if int(k.arg) < len(n.st8.langTags) {
			kbLang.choose(n.st8.langTags[k.arg])
		}
		n.st8.page = kbPageLetters
		n.closeLanguages()
		// The layout pass builds the layout picked and its geometry.
		ctx.RequestLayout()
		return
	case kbDismiss:
		// The whole gesture, and deliberately no character and no key code:
		// dismissing is not typing. The field hears EventFocusLost, withdraws
		// its request and this keyboard is gone on the next build; see
		// [gift.App.dismissSoftKeyboard].
		ctx.DismissSoftKeyboard()
		return
	case kbKeyCode:
		n.st8.down = k.key
		ctx.KeyDown(k.key, 0)
	}
	if k.r != 0 {
		ctx.TypeRune(k.r)
	}
	n.oneShot()
}

// typeRune types r and ends a shift that was armed for it.
func (n *keyboardNode) typeRune(ctx *gift.EventContext, r rune) {
	ctx.TypeRune(r)
	n.oneShot()
}

// oneShot ends shift after a key. Shift is one shot, the way it is on every
// touch keyboard and the way a physical shift is when it is held for one
// letter. There is no caps lock: it would need a second visual state and a
// double tap gesture to reach, and a kiosk form asks for a name and not for a
// paragraph in capitals.
func (n *keyboardNode) oneShot() { n.st8.shift = false }

// closeLanguages drops the language page.
func (n *keyboardNode) closeLanguages() { n.st8.langs, n.st8.langTags = nil, nil }

// accentsOf returns the row a long press on k opens, or nil.
func (n *keyboardNode) accentsOf(k kbKey) []kbOption {
	if k.cmd != kbChar || k.r == 0 || n.lay == nil || n.lay.accents == nil {
		return nil
	}
	return n.lay.accents[k.r]
}

// openPopup opens the row of accents opts above the key at index i: its first
// option, the key's own character, over the key, and the rest to the right of
// it, or to the left where the keyboard ends.
func (n *keyboardNode) openPopup(i int, opts []kbOption) {
	kr := n.rects[n.st8.slot()][i]
	cell := max(kr.Width(), kbKeyHeight*0.8)
	w := float32(len(opts))*cell + 2*kbPopupPad
	h := kbKeyHeight + 2*kbPopupPad
	x := kr.Min.X - kbPopupPad
	if right := n.w - n.pad.Right; x+w > right {
		x = right - w
	}
	x = max(x, n.pad.Left)
	y := max(kr.Min.Y-h-2, 0)
	n.st8.popup = kbPopup{open: true, opts: opts, rect: geom.Rc(x, y, x+w, y+h), cell: cell}
}

// optionAt returns the option of the open row under the device space point p.
// Only the horizontal position counts, and a finger past either end selects
// the option at that end, so a finger that drifts off the row keeps a choice.
func (n *keyboardNode) optionAt(ctx *gift.EventContext, p geom.Point) int {
	pp := &n.st8.popup
	x := p.X - ctx.DeviceBounds().Min.X - pp.rect.Min.X - kbPopupPad
	i := int(x / pp.cell)
	if x < 0 {
		i = 0
	}
	return min(max(i, 0), len(pp.opts)-1)
}

// keyOf returns the key at the flat index i on the page that is showing.
func (n *keyboardNode) keyOf(i int) kbKey {
	page := n.st8.pageOf(n.lay)
	for r := range kbRows {
		if i < len(page.rows[r]) {
			return page.rows[r][i]
		}
		i -= len(page.rows[r])
	}
	return kbKey{}
}

// keyAt returns the flat index of the key under the device space point p, or
// -1 for a press that landed in a gap.
//
// The comparison happens in device space, which is where [gift.Event.Pos]
// lives; see [textFieldNode.offsetOf] for why that distinction is not
// academic.
func (n *keyboardNode) keyAt(ctx *gift.EventContext, p geom.Point) int {
	if n.lay == nil {
		return -1
	}
	b := ctx.DeviceBounds()
	rects := &n.rects[n.st8.slot()]
	page := n.st8.pageOf(n.lay)
	i := 0
	for r := range kbRows {
		for range page.rows[r] {
			if rects[i].Translate(b.Min).Contains(p) {
				return i
			}
			i++
		}
	}
	return -1
}

// KeyRectForTest returns the rectangle of a key on the page that is showing,
// in the local space of the keyboard node, and whether there is such a key.
// A key is found by its label, such as "a", "?123" or "Français" on the
// language page, or by the name of a key whose label is a glyph or changes
// with the layout: "space", "shift", "backspace", "enter", "dismiss", "page"
// and "language". It reports false while no keyboard is up, which is the
// answer a test needs: a rectangle from the last keyboard would send a tap
// into the form behind it. Add the origin of the keyboard node's bounds to it
// to get a point to press.
//
// It exists because a key is not a node: there is nothing for a gifttest
// selector to find, by the deliberate design of [keyboardNode]. It is
// exported rather than hidden in an export_test file because a *user's* test
// of a form on a kiosk needs it for exactly the same reason gift's own tests
// do, and giving them no way to press a key would make the keyboard
// untestable outside this package.
func KeyRectForTest(label string) (geom.Rect, bool) {
	n := kbLive
	if n == nil || n.lay == nil {
		return geom.Rect{}, false
	}
	page := kbState.pageOf(n.lay)
	i := 0
	for r := range kbRows {
		for k := range page.rows[r] {
			if key := &page.rows[r][k]; key.label == label || key.id == label {
				return n.rects[kbState.slot()][i], true
			}
			i++
		}
	}
	return geom.Rect{}, false
}

// --- modifiers ---------------------------------------------------------------

// Font sets the font the key labels are shaped and drawn with, overriding
// [SetDefaultFont] for this keyboard only.
func (v KeyboardView) Font(f Font) KeyboardView { v.font = f; return v }

// FontSize sets the em size of the key labels in pixels. It does not change
// the size of the keys, which is a touch target and not a text measurement;
// see [kbKeyHeight].
func (v KeyboardView) FontSize(s float32) KeyboardView {
	if !isFinite(s) || s <= 0 {
		panic("gift/ui: OnScreenKeyboard.FontSize must be a finite number greater than zero")
	}
	v.size = s
	return v
}

// Foreground sets the colour of the key labels.
func (v KeyboardView) Foreground(c Color) KeyboardView { v.fg, v.hasFG = c, true; return v }

// KeyFace sets the fill of a key at rest, replacing the themed
// [ColorControl].
func (v KeyboardView) KeyFace(c Color) KeyboardView { v.keyFace, v.hasFace = c, true; return v }

// PressedKeyFace sets the fill of the key under the finger, replacing the
// themed [ColorControlPressed].
func (v KeyboardView) PressedKeyFace(c Color) KeyboardView {
	v.keyPressed, v.hasPressed = c, true
	return v
}

// ShiftColor sets the fill of the shift key while shift is armed, replacing
// the themed [ColorAccent].
func (v KeyboardView) ShiftColor(c Color) KeyboardView {
	v.keyAccent, v.hasAccent = c, true
	return v
}

// Padding sets the same padding on all four edges around the keys, replacing
// the default of [kbPadding].
func (v KeyboardView) Padding(f float32) KeyboardView { v.setPadding(f); return v }

// PaddingInsets sets the padding per edge, replacing any previous padding.
func (v KeyboardView) PaddingInsets(i geom.Insets) KeyboardView { v.setPaddingInsets(i); return v }

// Frame fixes both axes. Pass [geom.Unbounded]() for an axis that should stay
// free; the width then falls back to [kbDefaultWidth] and the height to five
// rows of keys.
//
// Fixing the height does not resize the keys. They stay a fingertip tall and
// the rows are clipped at the bottom, which is the honest outcome of asking
// for less room than a keyboard needs.
func (v KeyboardView) Frame(w, h float32) KeyboardView { v.setFrame(w, h); return v }

// MinWidth raises the minimum width of the keyboard, and the maximum with it
// if that is lower; see [frameSpec].
func (v KeyboardView) MinWidth(f float32) KeyboardView { v.setMinWidth(f); return v }

// MinHeight raises the minimum height of the keyboard; see [frameSpec].
func (v KeyboardView) MinHeight(f float32) KeyboardView { v.setMinHeight(f); return v }

// MaxWidth lowers the maximum width of the keyboard; see [frameSpec].
func (v KeyboardView) MaxWidth(f float32) KeyboardView { v.setMaxWidth(f); return v }

// MaxHeight lowers the maximum height of the keyboard; see [frameSpec].
func (v KeyboardView) MaxHeight(f float32) KeyboardView { v.setMaxHeight(f); return v }

// Background fills the panel behind the keys, replacing the themed
// [ColorSurface].
func (v KeyboardView) Background(b Background) KeyboardView { v.setBackgroundSpec(b); return v }

// Border strokes the inside of the panel, replacing the themed hairline.
func (v KeyboardView) Border(b Border) KeyboardView { v.setBorder(b); return v }

// Shadow draws a blurred copy of the panel behind it. It extends the paint
// bounds but not the layout size and not the hit area.
func (v KeyboardView) Shadow(s Shadow) KeyboardView { v.setShadow(s); return v }

// CornerRadius rounds the panel's background and border. It does not change
// the corners of the keys, which are [kbKeyRadius].
func (v KeyboardView) CornerRadius(f float32) KeyboardView { v.setCornerRadius(f); return v }

// Clip is accepted only as Clip(true), which is what a keyboard already does.
//
// A keyboard that did not clip would draw its bottom row outside its own
// bounds when a [KeyboardView.Frame] gave it less height than five rows need,
// on top of the form it is supposed to sit below, while the obstruction the
// scroll reveal avoids stayed the smaller rectangle. [TextFieldView.Clip]
// refuses the same thing for the same kind of reason.
func (v KeyboardView) Clip(b bool) KeyboardView {
	if !b {
		panic("gift/ui: Clip(false) on an OnScreenKeyboard; a keyboard smaller than its five " +
			"rows would paint them over the form it is sitting below")
	}
	return v
}

// Key sets the reconciliation key of this view among its siblings.
func (v KeyboardView) Key(s string) KeyboardView { v.setKey(s); return v }

// Flex makes the keyboard take a share of the remaining main axis space of its
// parent stack, proportional to f. In the [ZStack] it is meant to live in this
// does nothing; see [Overlay.Flex].
func (v KeyboardView) Flex(f float32) KeyboardView { v.setFlex(f); return v }
