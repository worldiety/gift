package ebiten

import (
	"image/color"
	"sync/atomic"

	"log/slog"
	"math"
	"os"
	"time"

	eb "github.com/hajimehoshi/ebiten/v2"
	"github.com/worldiety/gift"
	"github.com/worldiety/gift/cms"
	"github.com/worldiety/gift/geom"
	"github.com/worldiety/gift/internal/text"
	"github.com/worldiety/gift/metrics"
	"github.com/worldiety/gift/render"
)

// Config configures the window and the frame loop of [Run], and the game of
// [NewGame]. On Android and iOS there is no window: the fields that set one up
// (Title, X11ClassName, X11InstanceName, Width, Height) have no effect there;
// see [NewGame].
type Config struct {
	// Title is the window title.
	Title string

	// X11ClassName and X11InstanceName are the class and instance names in
	// the ICCCM WM_CLASS property of the window on Linux and other X11
	// systems, including XWayland. Empty selects Ebitengine's defaults,
	// "Ebitengine-Application" and "ebitengine-application".
	//
	// # Why this exists
	//
	// Desktop shells such as GNOME and KDE match a window to its desktop
	// entry by WM_CLASS against the entry's StartupWMClass. With the
	// defaults every gift application carries the same class, so two of them
	// running at once are grouped as one application in the panel, under
	// whichever desktop entry the shell found first. Set both to something
	// unique per application and put the class into StartupWMClass.
	X11ClassName, X11InstanceName string

	// Width and Height are the initial window size in logical pixels. Zero
	// or less selects 1280x720.
	Width, Height int

	// Logger is used for lifecycle and error paths only, never in the frame
	// path. A nil Logger means logging is off; this package never falls back
	// to slog.Default. See the project plan, section 15.
	Logger *slog.Logger

	// TPS is the tick rate, that is the number of update callbacks per
	// second. Zero or less ties the updates to the display instead: one
	// before every refresh (Ebitengine's SyncWithFPS), whatever the
	// display's rate.
	//
	// It does not set the frame rate. Ebitengine draws as often as the
	// display and the driver allow, and with a rate of its own several
	// updates may happen between two drawn frames, or none; the project
	// plan, section 6, is explicit about this.
	//
	// # Why one per refresh is the default
	//
	// Ebitengine counts the ticks a refresh affords against the clock and
	// rounds. Refreshes sixty times a second at sixty ticks a second sit on
	// the rounding boundary, and the small jitter of their timing pushes the
	// count to none and then two: measured on a Mac during a fling of a map,
	// 14 of 141 refreshes had no update, so nothing new to draw, and showed
	// the frame before once more, and 8 had two; on a Raspberry Pi 5, 11
	// and 10 of 141. The motion stuttered, although every refresh came on
	// time. Gift's time is the wall clock, not the tick count, so it loses
	// nothing by ticking once a refresh, and an animation gets every
	// refresh. [Config.IdleTPS] lowers the rate while nothing changes as
	// before.
	TPS int

	// IdleTPS, if greater than zero, lowers the tick rate to this value once
	// IdleFrames consecutive updates have changed nothing.
	//
	// # Why this exists
	//
	// Without change and without animation Ebitengine still ticks and draws
	// sixty times per second, because that is its model, and skipping the
	// draw is a separate decision, [Config.DrawOnDemand]. On a Raspberry Pi
	// that constant load is heat, and heat is thermal throttling, which then
	// shows up as missed frame intervals in a measurement that has nothing to
	// do with the scene. Lowering the tick rate while nothing happens is the
	// sanctioned countermeasure — an application policy, not a second
	// presentation path.
	//
	// It is off by default because it changes what is being measured. A
	// benchmark must state whether it was on.
	IdleTPS int

	// IdleFrames is the number of unchanged updates before the idle tick
	// rate is applied. Zero or less selects sixty, that is about a second.
	IdleFrames int

	// DrawOnDemand skips drawing a frame when nothing on the screen has
	// changed, and leaves the previous frame standing instead.
	//
	// # Why this exists next to IdleTPS
	//
	// IdleTPS lowers the *update* rate. Ebitengine calls Draw once per
	// display refresh whatever the tick rate is, and gift used to paint the
	// whole display list in every one of them: sixty full frames a second of
	// shaders, glyph quads and blurred glass for a screen that shows a clock
	// changing once a minute. On a Raspberry Pi in a closed housing that is
	// the heat. Lowering the tick rate alone does not touch it.
	//
	// With this set, Ebitengine is told not to clear the screen between
	// frames — its documented way to skip drawing, see
	// ebiten.SetScreenClearedEveryFrame — and Draw paints only when
	//
	//   - the tree changed since the last paint ([gift.App.NeedsPaint]),
	//     which is also what every animation, caret blink, progress bar and
	//     control transition keeps true while it runs,
	//   - the renderer left work for another frame ([Renderer.NeedsFrame]:
	//     picture uploads the per frame budget deferred),
	//   - or the screen changed size, or the frame is one of the first two.
	//
	// Everything else is a refresh with nothing to say, and costs a single
	// copy of the retained frame inside Ebitengine. A screenshot through the
	// automation interface shows that retained frame too, so a driver sees
	// what the user sees and not a frame painted for its benefit.
	//
	// # What it relies on
	//
	// That nothing appears on the screen without a paint request. That is
	// the discipline gift already keeps — a painter that reads the clock
	// enrols with Animate, a picture that arrives invalidates its node — and
	// it is what [Config.IdleTPS] has been measuring idleness with. A
	// painter that changes its output silently shows the old frame until
	// something else repaints; that is a bug in the painter, and with this
	// flag it becomes visible instead of being papered over at sixty hertz.
	//
	// It is off by default because it changes what a frame measurement
	// means. The frame interval is still taken once per display refresh,
	// drawn or skipped, so a still scene reports the refresh rate and not
	// the rate of drawn frames. The draw time leaves a skipped refresh out,
	// except under [Config.DirectToScreen], where it is recorded as a draw
	// that took almost no time. A benchmark must state whether it was on;
	// kiosks and appliances want it on.
	DrawOnDemand bool

	// DirectToScreen draws the frame straight into Ebitengine's final
	// screen instead of its offscreen.
	//
	// # Why
	//
	// Ebitengine hands Draw an offscreen and copies it onto the real
	// framebuffer afterwards. That copy is a full screen pass of its own, and
	// on a Raspberry Pi at 1920x1080 a full screen pass is most of a frame:
	// measured on a Pi 400, a single fill through the offscreen took 22.1 ms,
	// the same fill into the final screen 14.8 ms. Rendering at a lower
	// resolution and letting the copy scale did not help (23.2 ms): the cost
	// is the copy, not the content.
	//
	// # How
	//
	// Draw paints the display list and only marks the offscreen as modified,
	// so that Ebitengine presents the frame; the list is then submitted in
	// DrawFinalScreen onto the framebuffer. Ebitengine keeps presenting for a
	// few frames after the last change, and clears the framebuffer before
	// each of them, so those frames submit the last list again; after that it
	// stops swapping and the screen keeps the frame.
	//
	// The old path is taken for a frame whose offscreen and framebuffer
	// differ in size (a letterboxed window), and for a frame the automation
	// interface captures, because the framebuffer cannot be read back.
	//
	// # Only under OpenGL
	//
	// Drawing into the framebuffer in several passes needs a framebuffer
	// that keeps what the passes before drew. OpenGL keeps it; Ebitengine's
	// Metal driver begins every render pass on the screen with a clear, and
	// a frame has more than one whenever anything else is written in the
	// middle of it: a picture uploaded, a new glyph put into the atlas. The
	// screen then showed the text of the frame on black, in every frame that
	// loaded something, which on a Mac was a map flickering black while it
	// was panned. So under any other graphics library than OpenGL the field
	// is ignored and every frame takes the offscreen, which there costs a
	// copy a Mac's GPU does not notice. The Raspberry Pi it exists for runs
	// OpenGL ES.
	DirectToScreen bool

	// NominalFrameInterval is the interval the display is expected to hold,
	// for example 16667 microseconds at sixty hertz. Zero or less derives it
	// from TPS.
	//
	// # Why this is a field and not simply TPS
	//
	// TPS is the update rate. FrameInterval measures the distance between two
	// draw callbacks, and Ebitengine draws as often as the display and the
	// driver allow, which is a different number — the project plan,
	// section 6, is explicit that several updates may happen between two
	// frames. Deriving the frame threshold from the tick rate is therefore an
	// assumption, and it is only correct when the two happen to coincide,
	// which is the common sixty hertz case and nothing more. Set this field
	// when they do not, for example on a 50 Hz panel.
	NominalFrameInterval time.Duration

	// IntervalTolerance is the slack added to the nominal interval before a
	// frame counts as missed. Zero selects
	// [metrics.DefaultIntervalTolerance].
	//
	// It exists because the obvious thing is wrong. A strict comparison
	// against the bare nominal interval reported 50 % of the frames of a
	// cleanly timed measurement as missed; the project plan, section 13,
	// therefore binds the threshold at 17.17 ms for sixty hertz, that is
	// 16.667 plus 0.5. Run used to construct its default timer with the raw
	// nominal interval, so every consumer that did not bring its own timer
	// silently measured against the retracted threshold.
	IntervalTolerance time.Duration

	// WarmupFrames is the number of leading frame intervals to discard. Zero
	// selects [metrics.DefaultWarmupIntervals]; a negative value keeps all of
	// them.
	//
	// Opening a window costs a first interval of well over a hundred
	// milliseconds, and at the default history size a sixty second run can
	// never evict it again. It is warm-up, not a missed frame, and the
	// project plan, section 13, judges the scene and not the startup.
	WarmupFrames int

	// AudioSampleRate is the rate of the one audio device of the process,
	// which every video plays its sound at. Zero is 48000, the rate of most
	// video sound. The device is opened by the first sound that plays, not
	// before; an application that never plays a video opens none.
	AudioSampleRate int

	// OnRenderer, if non nil, is called once with the renderer before the
	// window opens. It is how an application reaches [RendererStats].
	//
	// The renderer belongs to the UI executor, so the only place the
	// application may legally read those counters from is OnUpdate.
	OnRenderer func(*Renderer)

	// OnUpdate runs once per update, after input has been dispatched into
	// gift and before gift builds and lays out.
	//
	// # Why it survived WU-H
	//
	// It used to be the only way an application could get anything to happen,
	// and the example abused it as a substitute for input. It is kept, with a
	// narrower job: it is the tick hook. Animations, timers, a benchmark that
	// stops after sixty seconds and a headless driver all need a callback per
	// update that is not an input event, and none of them are served by the
	// event model. What it is no longer is the input path — that is
	// [inputBridge], and an application writes no code for it.
	//
	// Returning [Terminate] stops the loop and makes [Run] return nil, which
	// is how a benchmark run exits after a fixed duration. Any other non nil
	// error stops the loop and is returned by [Run].
	OnUpdate func() error

	// AssetStats supplies the image pipeline counters for the measurement
	// report. It may be nil.
	//
	// It is here rather than filled in automatically because the backend
	// does not own the pipeline and must not import ui to find it: the
	// project plan, section 3, keeps fachliche Controls out of the backend.
	// The application owns the pipeline, so the application hands over the
	// one line that reads it. Without this the decode, disk cache and budget
	// counters are unreachable in a running program, which is exactly the
	// cold versus warm evidence section 12 step 4 names as its deliverable.
	//
	//	cfg.AssetStats = ui.ImagePipelineStats
	AssetStats func() metrics.AssetStats

	// GlassQuality pins the glass material's quality level for the whole run.
	// The zero value is [render.Adaptive], which is the measurement based
	// policy of the project plan, section 8.
	//
	// Pin it for anything that is meant to be compared with anything else.
	// Section 13 does not treat that as advice: an adaptive run changes how
	// much work it does part way through, so its frame time distribution is
	// two distributions with a seam in the middle, and the seam moves with
	// the machine.
	GlassQuality render.GlassQuality

	// Textures configures the texture cache: how many bytes of pictures are
	// uploaded per drawn frame and how many may be resident. The zero value
	// selects the defaults of [TextureConfig]. A picture larger than the per
	// frame budget is uploaded in bands over several frames; on a Raspberry
	// Pi a smaller budget trades a picture that arrives a few frames later
	// for frames that keep their time while it does.
	Textures TextureConfig

	// Touchscreen selects the touch panel that is read directly from the
	// kernel on Linux, past the display server: the empty string finds one
	// — a direct touch device with the multitouch protocol B, the touch
	// screen of a Raspberry Pi display — a device path such as
	// /dev/input/event4 names one, and "off" reads none. The environment
	// variable GIFT_TOUCHSCREEN overrides it with the same values.
	//
	// Under X11 and XWayland a touch screen reaches the window as an
	// emulated mouse: one finger, no time stamps, one position per tick.
	// Read directly it has every finger — a pinch works — and every sample
	// with the time the panel took it, which gift resamples to the frame
	// the way Android does, so that a dragged list moves without judder and
	// a fling starts at the speed the finger had. The emulated mouse is
	// ignored while a finger is on the panel. Other platforms ignore the
	// field and use Ebitengine's own touch input.
	Touchscreen string

	// NoMouse stops reading the mouse and only the mouse; the keyboard, the
	// touches and the touch panel still arrive. It is for screenshots taken
	// through the automation interface: the mouse is polled every tick, so
	// without it a hover shows wherever the operator's cursor happens to rest
	// over the window, and a picture of an open menu has a highlighted row
	// on one machine and none on the next. A build with the giftauto tag
	// sets it when the environment has GIFT_CAPTURE, as docs/capture does,
	// so a program that does not choose its own Config is covered too. A drag
	// from another application is no reading of the mouse and still arrives;
	// see drop.go.
	//
	// It is always set on Android and iOS, where Ebitengine reads no mouse
	// and the cursor it reports would sit at the top left corner and hover
	// there.
	NoMouse bool

	// NoNativeKeyboard keeps the system keyboard of Android and iOS away from
	// text fields. It changes nothing elsewhere, where there is no system
	// keyboard to keep away.
	//
	// Without it, on Android and iOS, text fields get the system keyboard,
	// through Ebitengine's exp/textinput: the backend reports it with
	// [gift.App.SetPlatformKeyboardAvailable], so a field that gains the
	// focus asks for a keyboard without ui.SetOnScreenKeyboard, and while the
	// system keyboard is up [gift.App.PlatformKeyboardActive] is true and
	// ui.OnScreenKeyboard draws nothing. TextField, SecureField, SearchField,
	// TextArea and CodeEditor are served. DateField and TimeField are not
	// gift.TextInputClients and keep the drawn keyboard, so a mobile
	// application places ui.OnScreenKeyboard for them.
	//
	// Password fields get the system keyboard too, in its normal mode:
	// Ebitengine cannot ask for password mode, so the keyboard may learn and
	// suggest what is typed into them. An application for which that is not
	// acceptable sets this and turns ui.SetOnScreenKeyboard on, which gives
	// every field gift's drawn keyboard. See imeBridge for the protocol and
	// the project plan, section 52, for the decision.
	NoNativeKeyboard bool

	// NoInput disables the input bridge. It exists for a measurement run that
	// must not be perturbed by a cursor that happens to rest over a button,
	// and for a test harness that dispatches events into [gift.App] itself.
	NoInput bool

	// Density, when positive, replaces the density the monitor reports. A
	// Raspberry Pi reports 1 for every panel, which is too small for a
	// finger on a panel of 200 pixels per inch and more; package kiosk sets
	// the density by the panel's pixels per inch and the scale of its
	// settings. It is a chosen density, rounded to a quarter and rendered
	// at the pixels of the screen; see [gift.App.SetChosenDensity].
	//
	// A scale in .wdygift/config.json in the home directory, {"scale": 2},
	// replaces it: it is the person's word on a display the desktop gets
	// wrong, for every gift application. Read once, when Run starts.
	// Android and iOS have no such file; it is not read there. [SetDensity]
	// replaces both while the program runs.
	Density float64

	// SafeArea is a safe area that is always there, in logical pixels: the
	// edges of a kiosk panel behind a bezel, or of a television that
	// overscans the picture. Zero, the default, is none. See
	// [gift.App.SetSafeArea] for what gift does with it.
	//
	// It is merged with what the platform reports through [SetSafeArea],
	// edge by edge, and the larger of the two is in force: a phone that
	// reports its status bar and a bezel that hides the same strip do not
	// add up to twice the strip.
	SafeArea geom.Insets
}

// Terminate is the error that stops the frame loop without making [Run] fail.
// It is Ebitengine's termination sentinel under a name that does not require
// the application to import Ebitengine.
var Terminate = eb.Termination

// Run opens a window and drives app until it is closed.
//
// # Frame model
//
// This is the place where the project plan, section 6, becomes code. The two
// halves of a gift frame are wired to the two Ebitengine callbacks and to
// nothing else:
//
//   - [gift.App.Update] — build, reconciliation and layout — runs in
//     Ebitengine's Update, which may run several times before a frame is
//     drawn and, under load, not at all between two frames.
//   - [gift.App.Paint] — the display list — runs in Ebitengine's Draw, once
//     per drawn frame, and the whole visible list is redrawn every time.
//     There is no partial screen repaint and no dirty rectangle. Under
//     [Config.DrawOnDemand] a refresh with nothing new to show is not a
//     drawn frame: Paint is not called and the previous frame stays on the
//     screen.
//
// The core rejects the two crossings with a panic, and this function does not
// work around that: anything budgeted per drawn frame is counted in Draw, and
// anything that has to happen per tick is counted in Update.
//
// Run must be called from the goroutine that created app, because that
// goroutine is the UI executor, and Ebitengine calls back on the goroutine
// that called it.
//
// On Android and iOS, where the operating system drives the frame loop, Run
// returns an error at once; hand the game of [NewGame] to Ebitengine's mobile
// package instead.
func Run(app *gift.App, cfg Config) error {
	if app == nil {
		panic("gift/backend/ebiten: Run with a nil App")
	}
	if mobilePlatform {
		return errRunOnMobile
	}
	s, err := newSession(app, cfg)
	if err != nil {
		return err
	}
	defer s.close()
	g := s.g

	eb.SetWindowTitle(cfg.Title)
	eb.SetWindowSize(windowSize(g.w, g.h, g.density, g.startScale()))
	eb.SetWindowResizingMode(eb.WindowResizingModeEnabled)

	if cfg.Logger != nil {
		cfg.Logger.Info("gift/backend/ebiten: starting",
			slog.String("title", cfg.Title),
			slog.Int("width", g.w), slog.Int("height", g.h),
			slog.Int("tps", g.busyTPS), slog.Int("idle_tps", cfg.IdleTPS))
	}

	err = eb.RunGameWithOptions(s.game(), runOptions(cfg, g.r.WorkingSpace()))
	// Back on the main thread, where a native drag layer is taken down.
	g.closeDrops()
	if cfg.Logger != nil {
		// Skipped refreshes are the evidence that DrawOnDemand works: on an
		// idle kiosk they outnumber the drawn frames by orders of
		// magnitude.
		cfg.Logger.Info("gift/backend/ebiten: stopped",
			slog.Uint64("frames", g.r.Stats().Frames),
			slog.Uint64("skipped", g.skipped))
	}
	return err
}

// session is everything [Run] and [NewGame] set up before Ebitengine is
// handed a game: the game itself and what has to be taken down when it stops.
//
// The two entry points differ only in who drives the loop. On a desktop
// [Run] calls RunGame and returns when the window closes, so it closes the
// session itself. On Android and iOS the operating system owns the process
// and the loop, Ebitengine is handed the game through its mobile package,
// and nothing returns: the session of [NewGame] stays open until the
// process ends, which is when the operating system takes its resources back.
type session struct {
	g *game

	// closers run in reverse order, as the defers of Run did when this was
	// its body.
	closers []func()
}

// game is the value Ebitengine is given: the game, or the game behind
// [directGame] when it draws into the final screen. Ebitengine asks for that
// interface when it is handed the game; only a game that has the method gets
// the final screen.
func (s *session) game() eb.Game {
	if s.g.direct || s.g.display != nil {
		return directGame{s.g}
	}
	return s.g
}

// close takes the session down; see [session.closers].
func (s *session) close() {
	for i := len(s.closers) - 1; i >= 0; i-- {
		s.closers[i]()
	}
	s.closers = nil
}

// newSession builds the renderer, the game and the input bridge for app. It is
// the body Run had before there was a second entry point, without the window:
// it sets nothing a mobile platform lacks.
func newSession(app *gift.App, cfg Config) (*session, error) {
	if autoEnabled && os.Getenv("GIFT_CAPTURE") != "" {
		cfg.NoMouse = true
	}
	if mobilePlatform {
		// Ebitengine v2.10.5 reads no mouse on Android or iOS: its
		// internal/ui/input_mobile.go updates keys, runes and touches only, and
		// an iPad's pointer arrives as touches. The cursor it reports would sit
		// at (0, 0) and hover whatever is there.
		cfg.NoMouse = true
	}
	w, h := cfg.Width, cfg.Height
	if w <= 0 {
		w = 1280
	}
	if h <= 0 {
		h = 720
	}
	// busy is the tick rate while anything changes, and tps the rate the
	// metrics take a nominal frame interval from: one update per refresh
	// unless the application asked for a rate, and the refresh then
	// assumed to be sixty hertz, as before.
	tps, busy := cfg.TPS, cfg.TPS
	if tps <= 0 {
		tps, busy = eb.DefaultTPS, eb.SyncWithFPS
	}
	idleAfter := cfg.IdleFrames
	if idleAfter <= 0 {
		idleAfter = 60
	}

	r, err := NewRenderer()
	if err != nil {
		return nil, err
	}
	if cfg.Textures != (TextureConfig{}) {
		r.SetTextures(NewTextureCache(cfg.Textures))
	}
	if err := r.SetWorkingSpace(WorkingSpace(cfg.Logger)); err != nil {
		// The wide video shaders did not compile. The frame is sRGB then,
		// which is what it was before there was a choice.
		if cfg.Logger != nil {
			cfg.Logger.Warn("gift/backend/ebiten: painting in sRGB", slog.Any("err", err))
		}
	}
	// The one route from a painter in ui to a texture in this package. gift
	// carries the service and never uses it; see [gift.App.SetImages].
	app.SetImages(r.Images())
	app.SetVideos(r.Videos(), newAudioOutput(cfg.AudioSampleRate))
	r.PinGlassQuality(cfg.GlassQuality)
	if cfg.OnRenderer != nil {
		cfg.OnRenderer(r)
	}

	s := &session{}

	// Measurement. Enabled is a compile time constant false without the
	// giftmetrics tag, so in an ordinary build this whole block, the closure
	// and every recording call below is dead code that the compiler removes.
	// With the tag it still does nothing unless GIFT_METRICS says otherwise.
	var rec *metrics.Recorder
	if metrics.Enabled() {
		nominal := cfg.NominalFrameInterval
		if nominal <= 0 {
			nominal = nominalFor(tps)
		}
		rec = metrics.Start(metrics.Options{
			Timer: metrics.FrameTimerOptions{
				Nominal:   nominal,
				Tolerance: cfg.IntervalTolerance,
				Capacity:  metrics.DefaultFrameHistory,
				Warmup:    cfg.WarmupFrames,
			},
			Core: func() metrics.CoreStats { return coreMetrics(app) },
			Renderer: func() metrics.RendererStats {
				return rendererMetrics(r.Stats(), r.Atlas().Stats(), r.Textures().Stats(),
					r.Targets().Stats(), r.GlassPolicy().Stats())
			},
			// The shaper is the process wide one of internal/text, which is
			// what ui.Text measures through. The backend may not import ui —
			// the project plan, section 3 — so this is the only place both
			// sides can meet.
			Shaper: func() metrics.ShaperStats { return shaperMetrics(text.Default().Stats()) },
			Asset:  cfg.AssetStats,
		})
		s.closers = append(s.closers, func() { _ = rec.Close() })
	}

	g := &game{
		app:       app,
		input:     newInputBridge(app),
		r:         r,
		rec:       rec,
		log:       cfg.Logger,
		onUpdate:  cfg.OnUpdate,
		activeTPS: busy,
		busyTPS:   busy,
		idleTPS:   cfg.IdleTPS,
		idleAfter: idleAfter,
		onDemand:  cfg.DrawOnDemand,
		direct:    cfg.DirectToScreen,
		w:         w,
		h:         h,
		vw:        float64(w),
		vh:        float64(h),

		systemScale: newSystemScale(),
		density:     cfg.density(),
		display:     newDisplayPass(cfg.Logger),
		safe:        newSafeAreaState(cfg.SafeArea),
	}
	s.g = g
	// The game the platform's mailboxes wake; see [platformGame]. A session
	// that ends lets go of it again, unless a later one has taken its place,
	// so that the mailbox does not keep a finished game and its renderer
	// reachable for the rest of the process.
	platformGame.Store(g)
	s.closers = append(s.closers, func() {
		if platformGame.CompareAndSwap(g, nil) {
			closeBack()
		}
	})
	if cfg.NoInput {
		g.input = nil
	} else {
		g.input.noMouse = cfg.NoMouse
		g.input.log = cfg.Logger
		if g.input.dropped != nil {
			// Files on the three desktop systems; the native layer of the
			// first update may add the rest. See drop.go.
			app.SetDropCapabilities(gift.DropCapabilities{Kinds: gift.DropFile})
		}
		if !cfg.NoMouse && !mobilePlatform {
			// See [inputBridge.focused].
			g.input.focused = eb.IsFocused
		}
		if !cfg.NoMouse {
			// Here, on the main thread, which AppKit wants for its event
			// monitor; Run is on it, because RunGame has to be.
			g.input.wheelPhases = openWheelPhases()
		}
		if !cfg.NoNativeKeyboard && mobilePlatform {
			g.input.ime = newIMEBridge(app, cfg.Logger, func() float64 { return float64(app.Density()) })
			// Here and nowhere else, on the goroutine that drives the App:
			// the fields ask for a keyboard because there is one to serve
			// them. See [gift.App.SetPlatformKeyboardAvailable].
			app.SetPlatformKeyboardAvailable(true)
		}
		if systemBack {
			// The touch that begins the back gesture reaches the App before
			// the system takes it over; see [gift.App.SetBackGestureEdge].
			app.SetBackGestureEdge(androidBackEdge)
		}
		if !mobilePlatform {
			// A phone has no /dev/input to read and no permission to read
			// it; its touches arrive through Ebitengine.
			g.input.attachPanel(cfg.Touchscreen, cfg.Logger, g.wake)
			s.closers = append(s.closers, g.input.detachPanel)
		}
	}

	// Before the first update and on this goroutine, which is the UI
	// executor: the seam has to hold the App before the first update can
	// deliver anything to it. Compiled away without the giftauto tag.
	if autoEnabled {
		autoStart(app)
	}

	eb.SetTPS(busy)
	if cfg.DrawOnDemand || cfg.DirectToScreen {
		// With DirectToScreen the offscreen holds nothing but a marker;
		// clearing it every frame would be a full screen pass for nothing.
		eb.SetScreenClearedEveryFrame(false)
	}

	return s, nil
}

// runOptions are the options Run hands to Ebitengine.
//
// # The colour space
//
// The screen is tagged with the working space the renderer paints in, space,
// and never left unset: Ebitengine then tags the Metal layer on macOS as
// Display P3 whatever is painted into it (ebiten/v2@v2.10.5, run.go), and
// Core Animation showed gift's sRGB values, before there was a working
// space, as the more saturated P3 colours of the same numbers: pure red as
// the panel's red. Windows, Linux, Android and iOS are sRGB whatever this
// says; on iOS Ebitengine leaves the layer untagged, which is why
// [WorkingSpace] is sRGB there.
func runOptions(cfg Config, space *cms.Profile) *eb.RunGameOptions {
	return &eb.RunGameOptions{
		X11ClassName:    cfg.X11ClassName,
		X11InstanceName: cfg.X11InstanceName,
		ColorSpace:      screenColorSpace(space),
	}
}

// nominalFor is the nominal frame interval a tick rate implies, rounded up to
// a microsecond: 16.667 ms for sixty, which is the number the project plan,
// section 13, states and the one the tolerance of 0.5 ms is added to. The bare
// quotient is 16.666666 ms, and printing a threshold of 17.166666 ms next to a
// plan that binds 17.167 ms invites the reader to wonder which of the two the
// tool actually used.
//
// It is only the nominal value. What an interval is compared against is this
// plus [Config.IntervalTolerance]; both and their sum are in every report.
func nominalFor(tps int) time.Duration {
	if tps <= 0 {
		tps = 60
	}
	const step = float64(time.Microsecond)
	return time.Duration(math.Ceil(float64(time.Second)/float64(tps)/step) * step)
}

// game is the Ebitengine side of the frame loop.
type game struct {
	app *gift.App
	r   *Renderer
	rec *metrics.Recorder
	log *slog.Logger

	// cursor is the shape last given to Ebitengine; see [game.applyCursor].
	cursor gift.Cursor

	onUpdate func() error
	input    *inputBridge

	activeTPS, busyTPS, idleTPS, idleAfter int
	// idle is set while the game ticks at its idle rate; see [game.wake].
	idle      atomic.Bool
	idleCount int

	w, h     int
	lastDraw time.Time
	// vw and vh are the viewport in logical pixels as it is handed to
	// [gift.App.Update]: w and h, or, at a chosen density, the screen
	// divided by it, which need not be whole. See [game.LayoutF].
	vw, vh float64

	// onDemand is [Config.DrawOnDemand]. drawnSize is the screen size of the
	// frame last drawn, drawn the number of frames drawn and skipped the
	// number of refreshes that were not; see [game.mustDraw].
	onDemand  bool
	drawnSize geom.Size

	// direct is [Config.DirectToScreen]. list is the display list of the
	// frame last painted, finalSize the framebuffer size last seen, and
	// viaOffscreen says that the frame last painted went through the
	// offscreen and DrawFinalScreen only has to copy it.
	direct       bool
	list         *render.List
	finalSize    geom.Size
	viaOffscreen bool
	drawn        uint64
	skipped      uint64

	// screenKept is whether the graphics library keeps the framebuffer
	// between the render passes of a frame: zero until the first frame has
	// asked, then one or two; see [game.keepsScreen].
	screenKept uint8

	// shot is the read-back buffer of [game.capture]. It stays nil, and the
	// field itself is unreachable, without the giftauto build tag.
	shot []byte

	// scale reads the device scale factor of the monitor. It is a field for
	// the same reason [inputBridge.keyPressed] and [inputBridge.appendChars]
	// are: the platform reading is the one thing a test cannot perform, and
	// with it behind a function value everything around it becomes ordinary
	// arithmetic that a test binary can check.
	//
	// It is not merely a convenience here. Calling [eb.Monitor] from a test
	// binary on darwin does not return nil, as [monitorScale] assumed for a
	// while: it traps inside GLFW's platform initialisation, because the
	// pinned documentation says Monitor "must be called on the main thread
	// before ebiten.RunGame" and a test binary is neither. So without the
	// seam, [game.LayoutF] would have no test at all rather than a skipped
	// one.
	//
	// [Run] leaves it nil and [game.monitorScale] falls back to the real
	// reading, so the production path has no indirection to pay for.
	scale func() float64

	// systemScale is the scale the desktop asks for right now, where that
	// can differ from [game.scale]; 0 means it is unknown. Nil, as in tests,
	// means there is nothing to correct. See [newSystemScale].
	systemScale func() float64

	// density is the density that replaces the monitor's: the user's
	// scale or [Config.Density]; see [Config.density]. [SetDensity]
	// replaces it while the program runs; see [game.chosenDensity].
	density float64

	// outsideToLogical is the factor from Ebitengine's outside units to
	// gift's logical pixels that [game.LayoutF] applied last: one, unless
	// the system scale or the density of [game.density] made the logical
	// viewport differ from the outside size. A report of [SetSafeArea] is in
	// outside units and is converted with it. Zero, before the first layout,
	// is taken as one.
	outsideToLogical float64

	// safe is what [game.applySafeArea] applied last.
	safe safeAreaState

	// back is what [game.publishBack] reported last.
	back backState

	// display converts the frame into the colours of the display on its
	// way to the screen, nil where nothing does; see displayPass.
	display *displayPass
}

// monitorScale is the density reading LayoutF uses: the seam if a test
// installed one, the real monitor otherwise.
func (g *game) monitorScale() float64 {
	if g.scale != nil {
		return g.scale()
	}
	return monitorScale()
}

// Layout reports the logical screen size. Ebitengine calls it before the first
// Update, which is what makes the viewport known to the first build.
//
// It exists only to satisfy [eb.Game]. Ebitengine never calls it, because this
// type also implements [eb.LayoutFer] and the pinned documentation of
// Game.Layout says so itself: "If the game implements the interface LayoutFer,
// Layout is never called and LayoutF is called instead." Deleting it is not an
// option — the interface requires it — so it answers the same thing LayoutF
// does, in whole numbers, rather than being a second and divergent policy.
func (g *game) Layout(outsideWidth, outsideHeight int) (int, int) {
	w, h := g.LayoutF(float64(outsideWidth), float64(outsideHeight))
	return int(w), int(h)
}

// LayoutF reports the size of the offscreen gift draws into, in physical
// pixels.
//
// # What Ebitengine means by these numbers
//
// Quoted from the pinned module, ebiten/v2@v2.10.1, run.go:
//
//	LayoutF accepts a native outside size in device-independent pixels and
//	returns the game's logical screen size in pixels. The logical size is
//	used for 1) the screen size given at Draw and 2) calculation of the
//	scale from the screen to the final screen size. For 1), the actual
//	screen size is the logical size rounded up.
//
// Two things follow, and they are the whole of the project plan, section 18,
// on this side. The outside size is in *device-independent* units, so it is
// gift's logical viewport and is handed to [gift.App.Update] unchanged. The
// returned size is what the screen image at Draw is, and the ratio between
// the two is the scale Ebitengine applies on the way to the framebuffer.
// Returning the outside size unchanged — which is what this did until WU-W —
// therefore asks Ebitengine to take a 1x picture and filter it up to a 2x
// panel, which is the blur this work unit is about. Returning the outside
// size times the density makes that scale exactly one, and every pixel gift
// writes is a pixel of the display.
//
// # The density
//
// It comes from ebiten.Monitor().DeviceScaleFactor() and is rounded to an
// integer by [gift.App.SetDensity], which is the single rounding point of the
// project plan, section 18. It is read here, on every call, rather than once
// at start-up, because Ebitengine documents that Layout "is called almost
// every frame" and because a window dragged from a Retina panel to an
// external one changes the factor without any other notification. The cost is
// one method call and a float compare per frame.
//
// A density of the application's own, [Config.Density], the user's scale or
// [SetDensity], is a chosen one: [gift.App.SetChosenDensity] rounds it to a
// quarter, and the size returned is the screen's own pixels, so that a
// chosen 1.75 is rendered natively and not resampled.
//
// # What a fractional factor produces
//
// A monitor reporting 1.5 is rounded to 2, so this returns twice the outside
// size while Ebitengine's final screen is 1.5 times it. Ebitengine then
// *downsamples* by three quarters instead of upsampling by one half. That is
// supersampling: sharper than the 1x frame it replaces, softer than a true
// 1.5 would be, and it costs the fragments of a 2x frame. The plan excludes
// fractional scaling; this is what "round it and document the result" looks
// like in pixels.
//
// # When Ebitengine's factor is stale
//
// On X11 the factor is read once at start-up and never again; see
// [newSystemScale]. The outside size is the window's pixels divided by that
// stale factor, so where the desktop's current scale differs, the size is
// first converted back to pixels and then divided by the current one. The
// framebuffer Ebitengine scales to is unchanged by this, so the scale it
// applies stays one.
func (g *game) LayoutF(outsideWidth, outsideHeight float64) (float64, float64) {
	if g.input != nil && outsideWidth > 0 && outsideHeight > 0 {
		g.input.outsideW, g.input.outsideH = outsideWidth, outsideHeight
	}
	raw := g.monitorScale()
	// factor follows the outside size into logical pixels, so that a safe
	// area reported in outside units can follow it too; see
	// [game.outsideToLogical].
	factor := 1.0
	if g.systemScale != nil {
		if s := g.systemScale(); s > 0 && raw > 0 && s != raw {
			outsideWidth *= raw / s
			outsideHeight *= raw / s
			factor *= raw / s
			raw = s
		}
	}
	// Here, on the main thread, where the X server and Windows are asked
	// which display the window is on, and at most every two seconds.
	g.display.poll(time.Now())
	// A density of the application's own keeps the physical size of the
	// screen, outside times raw, and divides it into fewer logical pixels.
	// The viewport is that size divided by the density as it is, whole or
	// not, so that the frame is exactly the screen: at 1.75 a panel of 1920
	// pixels is 1097.14 logical ones, and a viewport of 1097 would leave a
	// column of the screen that no background covers.
	if chosen := g.chosenDensity(); chosen > 0 && raw > 0 {
		d := float64(g.app.SetChosenDensity(chosen))
		g.outsideToLogical = factor * raw / d
		if outsideWidth > 0 && outsideHeight > 0 {
			g.vw, g.vh = outsideWidth*raw/d, outsideHeight*raw/d
			g.w, g.h = int(g.vw), int(g.vh)
		}
		return wholeIfClose(g.vw * d), wholeIfClose(g.vh * d)
	}
	g.outsideToLogical = factor
	if outsideWidth > 0 && outsideHeight > 0 {
		g.w, g.h = int(outsideWidth), int(outsideHeight)
		g.vw, g.vh = float64(g.w), float64(g.h)
	}
	d := float64(g.app.SetDensity(raw))
	return float64(g.w) * d, float64(g.h) * d
}

// wholeIfClose returns v as the whole number it is up to the rounding of
// a division and a multiplication. Ebitengine rounds the screen size of
// LayoutF up, and 1097.142857 times 1.75 may come out a hair above 1920.
func wholeIfClose(v float64) float64 {
	if r := math.Round(v); math.Abs(v-r) < 1e-6 {
		return r
	}
	return v
}

// densityChoice is the density of [SetDensity], as the bits of a float64;
// zero is none.
var densityChoice atomic.Uint64

// SetDensity replaces the density of [Config.Density], and of the scale of
// the user configuration, while the program runs: the scale a kiosk's
// settings offer, as macOS offers "Larger Text" and "More Space". It is a
// chosen density, rounded to a quarter by [gift.StepDensity]; zero returns
// to what Run started with. It takes effect at the next frame, from any
// goroutine, and lays the application out anew at the size the screen has
// at that density.
func SetDensity(density float64) {
	if math.IsNaN(density) || density < 0 {
		density = 0
	}
	densityChoice.Store(math.Float64bits(density))
}

// chosenDensity is the density that replaces the monitor's this frame: the
// one of [SetDensity], else [game.density]; zero for the monitor's own.
func (g *game) chosenDensity() float64 {
	if d := math.Float64frombits(densityChoice.Load()); d > 0 {
		return d
	}
	return g.density
}

// monitorScale is the raw device scale factor of the monitor the window is
// on, or 1 when there is no monitor.
//
// # When it may be called
//
// The pinned documentation, ebiten/v2@v2.10.1 monitor.go, is explicit on two
// points and both matter here: [eb.Monitor] "returns nil before the main loop
// starts", and it "must be called on the main thread before
// ebiten.RunGame". This function is only ever reached from [game.LayoutF],
// which Ebitengine calls from inside its own loop on its own main thread, so
// production use satisfies both.
//
// The nil check is therefore for the window between process start and the
// first frame, not, as this comment claimed until WU-AA, for "the headless
// case a test binary runs in". A test binary does not get nil: on darwin the
// call traps inside glfw.platformInit, which is the documented rule being
// enforced rather than a bug. Nothing in a test may call this, and nothing
// does — [game.scale] is the seam that makes that possible.
func monitorScale() float64 {
	m := eb.Monitor()
	if m == nil {
		return 1
	}
	return m.DeviceScaleFactor()
}

// Update runs the application tick and gift's build and layout.
//
// Nothing here paints. Calling [gift.App.Paint] from an update is a contract
// violation that the core rejects with a panic, and it would also be wrong
// arithmetic: several updates may precede one drawn frame.
func (g *game) Update() error {
	var start time.Time
	if metrics.Enabled() {
		start = time.Now()
	}

	// Input first, and inside Update. Every handler an event fires runs here,
	// so a state write it makes is picked up by the g.app.Update below, in
	// this same tick. The project plan, section 6, allows build and layout
	// only in Update, and the UI executor assertion assumes exactly this.
	if g.input != nil {
		g.installDrops()
		g.input.poll()
	} else {
		discardPlatformInput()
	}

	if g.onUpdate != nil {
		if err := g.onUpdate(); err != nil {
			return err
		}
	}

	// One age tick of the shaping cache per update. It is deliberately not in
	// Draw: the cache is CPU work driven by layout, layout runs in Update,
	// and the atlas — which is GPU memory budgeted per drawn frame — is
	// ticked in EndFrame instead. See the project plan, section 6.
	text.Default().Tick()

	// The safe area the platform reported since the last tick, on the UI
	// goroutine and before the update that builds with it. Nothing new is a
	// comparison; see [game.applySafeArea].
	g.applySafeArea()

	err := g.app.Update(geom.Sz(float32(g.vw), float32(g.vh)))
	g.answerDrops()
	g.applyCursor()
	backBusy := false
	if err == nil {
		// What the platform's back action would do on the tree just built;
		// see [game.publishBack]. From here on a request of [Back] has a tree
		// to reach.
		backBusy = g.publishBack()
		if g.input != nil {
			g.input.backReady = true
			backBusy = backBusy || g.input.mailboxTaken || platformInputPending()
		}
	}

	// The idle policy reads the paint flag, which the update sets when a
	// build or a layout actually changed something. Reading it here, before
	// the draw clears it, is the only place where it says "this tick did
	// work".
	if g.idleTPS > 0 {
		// A back action performed this tick, one still waiting, or a report
		// to the listener counts as work: the requests are performed one per
		// tick, and the game that [Back] or [SetBackListener] woke must neither
		// fall back to its idle rate between them nor stay at the busy rate
		// the wake set behind the bookkeeping's back.
		g.applyIdlePolicy(g.app.NeedsPaint() || backBusy)
	}

	if metrics.Enabled() {
		g.rec.RecordUpdate(time.Since(start))
		g.rec.Tick()
	}
	g.logGlassLevel()
	return err
}

// applyCursor gives the mouse pointer the shape of what it is over; see
// [gift.App.Cursor]. Only a change reaches Ebitengine, which would otherwise
// ask the window system for the same shape in every tick.
func (g *game) applyCursor() {
	c := g.app.Cursor()
	if c == g.cursor {
		return
	}
	g.cursor = c
	shape := eb.CursorShapeDefault
	if c == gift.CursorText {
		shape = eb.CursorShapeText
	}
	eb.SetCursorShape(shape)
}

// logGlassLevel reports an adaptive quality change through the configured
// logger, once per change.
//
// # Why this is not a violation of the no-logging-in-the-frame-path rule
//
// The project plan, section 15, asks for two things and they are different
// things. "Zaehler statt Logzeilen" governs what the frame path writes per
// frame, and the effective glass level obeys it: it is
// [GlassPolicyStats.EffectiveLevel], a plain enum field. But the same section
// also asks for "`Warn` fuer degradierte Qualitaet, etwa Rueckfall auf Glass
// Reduced", and a fall back is not a per frame quantity — it happens a handful
// of times in a whole run. Only counting it meant the one event section 15
// names by name was invisible outside a giftmetrics build.
//
// The cost when nothing changed is a nil check and a bool load; no attribute
// is constructed, so the 0 B/op benchmark of the project plan, section 11, is
// unaffected. It runs after gift's build and layout, not between them.
func (g *game) logGlassLevel() {
	if g.log == nil {
		return
	}
	p := g.r.GlassPolicy()
	if p == nil {
		return
	}
	q, ok := p.TakeLevelChange()
	if !ok {
		return
	}
	s := p.Stats()
	if q == render.Full {
		g.log.Info("gift/backend/ebiten: glass quality restored",
			slog.String("level", q.String()),
			slog.Float64("material_area_fraction", s.AreaFraction),
			slog.Uint64("changes", s.Changes))
		return
	}
	// Warn, because this is degraded quality and section 15 names exactly
	// this case as its example of it.
	g.log.Warn("gift/backend/ebiten: glass quality degraded",
		slog.String("level", q.String()),
		slog.Bool("pinned", s.Pinned),
		slog.Duration("median_frame_interval", s.MedianInterval),
		slog.Float64("material_area_fraction", s.AreaFraction),
		slog.Uint64("changes", s.Changes))
}

// platformGame is the game the platform's mailboxes wake, through
// [wakePlatformGame], when it ticks at its idle rate (see [game.wake]): a
// report of [SetSafeArea], a request of [Back], a report of [CancelTouches] or
// [CancelBack], and a listener installed with [SetBackListener]. One game per
// process is what a phone runs, and what the platform's reports are about. It
// is nil until the first session exists, and nil again once the last one has
// ended; see [NewGame].
var platformGame atomic.Pointer[game]

// wakePlatformGame wakes the game the platform's mailboxes report to, if it
// ticks at its idle rate: what the platform reports is happening now.
func wakePlatformGame() {
	if g := platformGame.Load(); g != nil {
		g.wake()
	}
}

// wake raises the tick rate of an idle game at once. The touch panel calls
// it from its reader when a finger comes down, so the first touch after a
// pause is handled in the next frame and not in the next idle tick, which at
// an IdleTPS of ten is up to a tenth of a second later. SetTPS is safe from
// any goroutine; the bookkeeping is the update's, which sees the input and
// confirms the rate.
func (g *game) wake() {
	if g.idleTPS > 0 && g.idle.Load() {
		eb.SetTPS(g.busyTPS)
	}
}

// applyIdlePolicy raises or lowers the tick rate. See [Config.IdleTPS].
func (g *game) applyIdlePolicy(changed bool) {
	g.idle.Store(!changed && g.idleCount >= g.idleAfter)
	if changed {
		g.idleCount = 0
		if g.activeTPS != g.busyTPS {
			g.activeTPS = g.busyTPS
			eb.SetTPS(g.busyTPS)
		}
		return
	}
	if g.idleCount < g.idleAfter {
		g.idleCount++
		return
	}
	if g.activeTPS != g.idleTPS {
		g.activeTPS = g.idleTPS
		eb.SetTPS(g.idleTPS)
	}
	// A report that arrived between the update's look at its mailboxes and
	// the idle flag above found the game still busy, so its [game.wake] did
	// nothing, and the rate just lowered would make it wait a whole idle
	// tick: a back gesture that ends and nothing happens for a tenth of a
	// second. Looked at again now, after the flag and the lowered rate, every
	// report is either seen here or made late enough that its own wake sees
	// the flag and raises the rate after this lowered it.
	if g.wakePending() {
		g.idle.Store(false)
		g.activeTPS = g.busyTPS
		eb.SetTPS(g.busyTPS)
	}
}

// wakePending reports whether a mailbox of the platform holds something the
// next tick has to take out: a request of [Back], a report of [CancelTouches]
// or [CancelBack], a listener of [SetBackListener] that has not heard the
// answer yet, or a report of [SetSafeArea] not applied yet. Each is an atomic
// load and a comparison, and it runs only on ticks at the idle rate.
func (g *game) wakePending() bool {
	if g.input != nil && platformInputPending() {
		return true
	}
	if l := backListener.Load(); l != nil && l != g.back.reportedTo {
		return true
	}
	return safeAreaReport.Load() != g.safe.report
}

// Draw produces and submits the display list of one frame.
//
// Everything the project plan, section 11, budgets per drawn frame is counted
// here and not in Update, because Update runs at a different rate.
func (g *game) Draw(screen *eb.Image) {
	var start time.Time
	if metrics.Enabled() {
		start = time.Now()
		if !g.lastDraw.IsZero() {
			g.rec.RecordInterval(start.Sub(g.lastDraw))
		}
		g.lastDraw = start
	}

	g.display.upload()
	b := screen.Bounds()
	// Physical pixels, because [game.LayoutF] asked for a device sized
	// screen. That is the space the renderer works in — clips, the glass
	// region and the scene target are all measured against it — and it is
	// the density times the viewport [game.Update] hands to gift.
	size := geom.Sz(float32(b.Dx()), float32(b.Dy()))

	if g.direct {
		g.drawDirect(screen, size)
		if metrics.Enabled() {
			g.rec.RecordDraw(time.Since(start))
		}
		return
	}

	if g.onDemand {
		if !g.mustDraw(size) {
			g.skipped++
			g.r.SkipFrame()
			// A screenshot of a skipped refresh is the retained frame, which
			// is what the window shows. Painting a fresh one for it would
			// hide exactly the bug DrawOnDemand can introduce: a change
			// that never asked for a paint.
			if autoEnabled && autoWantsFrame() {
				autoFrame(g.capture(screen))
			}
			return
		}
		// The screen is no longer cleared for us, and the display list
		// does not have to cover every pixel: a window without a
		// background is legal. Clearing here is what keeps the previous
		// frame from showing through.
		screen.Clear()
	}
	g.drawn++
	g.drawnSize = size

	g.r.SetTarget(screen)
	g.r.BeginFrame(size)
	g.r.Submit(g.app.Paint())
	g.r.EndFrame()

	// The automation seam of the project plan's debugging tooling, and the
	// only place a screenshot of the *real* framebuffer can be taken: this is
	// the image the window presents. autoEnabled is a compile time constant
	// false without the giftauto build tag, so without it neither the branch
	// nor the read-back buffer exists. See automation_giftauto.go.
	if autoEnabled && autoWantsFrame() {
		autoFrame(g.capture(screen))
	}

	if metrics.Enabled() {
		g.rec.RecordDraw(time.Since(start))
	}
}

// drawDirect is Draw under [Config.DirectToScreen]: it paints, and leaves the
// drawing to [directGame.DrawFinalScreen].
func (g *game) drawDirect(offscreen *eb.Image, size geom.Size) {
	capture := autoEnabled && autoWantsFrame()

	if g.onDemand && !g.mustDraw(size) {
		g.skipped++
		g.r.SkipFrame()

		// The retained frame is on the framebuffer, which cannot be read;
		// a screenshot draws the last list into the offscreen instead. It
		// is the same list, so it is the same picture.
		if capture && g.list != nil {
			g.renderOffscreen(offscreen, size, g.list)
			autoFrame(g.capture(offscreen))
		}

		return
	}

	g.r.BeginPaint()
	g.list = g.app.Paint()
	g.drawn++
	g.drawnSize = size

	// A frame the framebuffer cannot hold as is, or one that has to be read
	// back, takes the offscreen path, and so does every frame under a
	// graphics library that clears the screen between two passes and every
	// frame converted into the display's colours, which is a pass of its own.
	if capture || g.finalSize != size || !g.keepsScreen() || g.display.active() {
		g.renderOffscreen(offscreen, size, g.list)
		g.viaOffscreen = true
		if capture {
			autoFrame(g.capture(offscreen))
		}

		return
	}

	// Nothing is drawn into the offscreen, but Ebitengine presents a frame
	// only when the offscreen was modified. One pixel says so.
	offscreen.Set(0, 0, color.Transparent)
	g.viaOffscreen = false
}

// keepsScreen reports whether the graphics library keeps the framebuffer
// between the render passes of a frame, which drawing straight into it
// needs; see [Config.DirectToScreen]. Only OpenGL does. It is asked once, in
// the first frame drawn: the library is chosen when the loop starts.
func (g *game) keepsScreen() bool {
	if g.screenKept == 0 {
		var di eb.DebugInfo
		eb.ReadDebugInfo(&di)
		g.screenKept = 2
		if di.GraphicsLibrary == eb.GraphicsLibraryOpenGL {
			g.screenKept = 1
		}
	}
	return g.screenKept == 1
}

// renderOffscreen draws list into the offscreen, the path of a frame without
// DirectToScreen.
func (g *game) renderOffscreen(offscreen *eb.Image, size geom.Size, list *render.List) {
	offscreen.Clear()
	g.r.SetTarget(offscreen)
	g.r.BeginFrame(size)
	g.r.Submit(list)
	g.r.EndFrame()
}

// directGame is the game with the final screen hook, under
// [Config.DirectToScreen] and wherever the frame may be converted into the
// colours of the display.
type directGame struct{ *game }

// DrawFinalScreen copies the offscreen onto the framebuffer, through the
// display's colours where they are converted, or under
// [Config.DirectToScreen] submits the display list onto it. It also runs for
// the few frames Ebitengine still presents after the last change; the
// framebuffer is cleared before each, so the last list is drawn again.
func (d directGame) DrawFinalScreen(screen eb.FinalScreen, offscreen *eb.Image, geoM eb.GeoM) {
	g := d.game
	b := screen.Bounds()
	g.finalSize = geom.Sz(float32(b.Dx()), float32(b.Dy()))

	if g.display.draw(screen, offscreen, geoM) {
		return
	}
	if !g.direct {
		eb.DefaultDrawFinalScreen(screen, offscreen, geoM)
		return
	}
	if g.viaOffscreen || g.list == nil || g.finalSize != g.drawnSize {
		op := &eb.DrawImageOptions{GeoM: geoM}
		screen.DrawImage(offscreen, op)
		return
	}

	g.r.SetFinalTarget(screen)
	g.r.BeginFrame(g.drawnSize)
	g.r.Submit(g.list)
	g.r.EndFrame()
}

// mustDraw decides whether a display refresh gets a new frame under
// [Config.DrawOnDemand]. It is a pure function of flags that are already
// there and allocates nothing.
func (g *game) mustDraw(size geom.Size) bool {
	switch {
	case g.drawn < 2:
		// The first frame, and the one after it: Ebitengine may present
		// the first before the window has its final size.
		return true
	case size != g.drawnSize:
		// A new screen image has undefined content.
		return true
	case g.app.NeedsPaint():
		return true
	case g.r.NeedsFrame():
		return true
	case g.display.takeChanged():
		// The same frame in other colours, through the final screen.
		return true
	}
	return false
}

// capture reads the framebuffer back into the reusable buffer and returns it
// as a [Frame].
//
// The buffer is kept between captures because a 1920x1080 read-back is 8 MiB
// and a driver script takes screenshots in a loop. It is handed out to the
// seam, which copies what it needs before returning; the seam is called
// synchronously from Draw for exactly that reason.
func (g *game) capture(screen *eb.Image) Frame {
	b := screen.Bounds()
	w, h := b.Dx(), b.Dy()
	if n := w * h * 4; cap(g.shot) < n {
		g.shot = make([]byte, n)
	} else {
		g.shot = g.shot[:n]
	}
	screen.ReadPixels(g.shot)
	// A screenshot is sRGB on every platform, so that it means the same
	// thing wherever it is looked at or compared. In a wider working space
	// gift's own colours come back to within a step; what only the wider
	// space holds is clipped.
	if ws := g.r.ws; ws != nil {
		_ = ws.toSRGB.Pixels(g.shot, cms.RGBAPremul8, g.shot, cms.RGBAPremul8)
	}
	return Frame{Width: w, Height: h, Pix: g.shot, Count: g.r.Stats().Frames}
}

// rendererMetrics converts the backend's own counters into the plain struct
// the metrics package defines.
//
// The conversion sits here and not there on purpose: metrics must not import
// a backend, or the backend could not call into it. See [metrics.RendererStats].
func rendererMetrics(s RendererStats, a AtlasStats, t TextureStats,
	g TargetStats, p GlassPolicyStats) metrics.RendererStats {
	return metrics.RendererStats{
		GlassOps:          s.GlassOps,
		GlassReducedOps:   s.GlassReducedOps,
		GlassFullOps:      s.GlassFullOps,
		GlassFallbacks:    s.GlassFallbacks,
		GlassStaticOps:    s.GlassStaticOps,
		GlassStaticBlurs:  s.GlassStaticBlurs,
		GlassPasses:       s.GlassPasses,
		GlassDrawCalls:    s.GlassDrawCalls,
		GlassLevel:        s.GlassLevel.String(),
		GlassPinned:       s.GlassPinned,
		GlassLevelChanges: p.Changes,
		LayerComposites:   s.Layers.Composites,
		LayerHits:         s.Layers.Hits,
		LayerDraws:        s.Layers.Draws,
		LayerThrough:      s.Layers.Through,
		StillHits:         s.Layers.StillHits,
		StillDraws:        s.Layers.StillDraws,
		Targets: metrics.TargetStats{
			Leases: g.Leases, Reuses: g.Reuses,
			Allocations: g.Allocations, Deallocations: g.Deallocations,
			Evictions: g.Evictions, AgeEvictions: g.AgeEvictions,
			Rejected: g.Rejected,
			Targets:  g.Targets, Bytes: g.Bytes, PeakBytes: g.PeakBytes,
		},
		Frames:             s.Frames,
		DrawCalls:          s.Batches,
		Ops:                s.Ops,
		SkippedNone:        s.SkippedNone,
		SkippedTransparent: s.SkippedTransparent,
		SkippedEmptyBounds: s.SkippedEmptyBounds,
		SkippedEmptyClip:   s.SkippedEmptyClip,
		SkippedOutsideClip: s.SkippedOutsideClip,
		SkippedZeroStroke:  s.SkippedZeroStroke,
		SkippedEmptyText:   s.SkippedEmptyText,
		SkippedNoImage:     s.SkippedNoImage,
		SkippedOccluded:    s.SkippedOccluded,
		UnknownKinds:       s.UnknownKinds,
		ShapeDrawCalls:     s.ShapeBatches,
		GlyphDrawCalls:     s.GlyphBatches,
		ImageDrawCalls:     s.ImageBatches,
		GlyphQuads:         s.GlyphQuads,
		ImageOps:           s.ImageOps,
		ShadowOps:          s.ShadowOps,
		ShadowSharpOps:     s.ShadowSharpOps,
		Atlas: metrics.AtlasStats{
			Hits: a.Hits, Misses: a.Misses,
			Rasterised: a.Rasterised, UploadedBytes: a.UploadedBytes,
			PageEvictions: a.PageEvictions, GlyphEvictions: a.GlyphEvictions,
			Rejected: a.Rejected,
			Pages:    a.Pages, Glyphs: a.Glyphs, Bytes: a.Bytes,
		},
		Textures: metrics.TextureStats{
			Uploads: t.Uploads, UploadedBytes: t.UploadedBytes,
			Deferred: t.Deferred, Rejected: t.Rejected,
			Evictions: t.Evictions, AgeEvictions: t.AgeEvictions,
			ExplicitReleases: t.ExplicitReleases, Deallocations: t.Deallocations,
			Stale:    t.Stale,
			Textures: t.Textures, Bytes: t.Bytes, PeakBytes: t.PeakBytes,
		},
	}
}

// shaperMetrics converts the shaping cache counters of internal/text into the
// plain struct the metrics package defines, for the same reason
// [rendererMetrics] exists: metrics must not import what calls into it.
func shaperMetrics(s text.Stats) metrics.ShaperStats {
	return metrics.ShaperStats{
		Present:      true,
		Hits:         s.Hits,
		Misses:       s.Misses,
		Evictions:    s.Evictions,
		AgeEvictions: s.AgeEvictions,
		ShapedGlyphs: s.ShapedGlyphs,
		Entries:      s.Entries,
		Bytes:        uint64(s.Bytes),
	}
}

// coreMetrics converts gift's own counters into the plain struct the metrics
// package declares. The conversion lives here, and not there, because
// metrics deliberately imports nothing from the framework it measures; the
// backend is the one place that holds both.
func coreMetrics(app *gift.App) metrics.CoreStats {
	d := app.Diagnostics()
	return metrics.CoreStats{
		Frames:         d.Frames,
		Builds:         d.Builds,
		Layouts:        d.Layouts,
		PaintedNodes:   d.PaintedNodes,
		PaintedOps:     d.PaintedOps,
		LiveNodes:      d.LiveNodes,
		LiveScopes:     d.LiveScopes,
		OverflowNodes:  d.OverflowNodes,
		OverflowExtent: d.OverflowExtent,
		Scrolls:        d.Scrolls,
		HitTests:       d.HitTests,
		InputEvents:    d.InputEvents,
	}
}
