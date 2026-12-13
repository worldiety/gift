//go:build linux && sailfish

package host

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"sync"
	"sync/atomic"
	"syscall"
	"unsafe"

	"github.com/ebitengine/purego"
	"github.com/hajimehoshi/ebiten/v2/mobile/ebitenmobileview"
	"golang.org/x/sys/unix"

	"github.com/worldiety/gift"
	backend "github.com/worldiety/gift/backend/ebiten"
	"github.com/worldiety/gift/geom"
)

// The host's toolkit wants its event loop on the process's main thread (Qt
// checks that QGuiApplication is created there), and the Go runtime starts
// main on it. Locking it in init keeps the main goroutine there until Run
// hands the thread to gift_host_run.
func init() {
	runtime.LockOSThread()
}

// abiVersion is GIFT_HOST_ABI_VERSION of gift_host.h.
const abiVersion = 2

// Results of render: GIFT_RENDER_* of gift_host.h.
const (
	renderOK     = 0
	renderFailed = 1
	renderEnded  = 2
)

// LibraryName is the file name of the host library [Run] loads by default,
// from the directory of the executable.
const LibraryName = "libgifthost.so"

// Options configures [Run].
type Options struct {
	// Library is the path of the host library. Empty selects the
	// environment variable GIFT_HOST_LIBRARY and, without it, LibraryName
	// in the directory of the executable.
	Library string

	// Config is handed to backend.NewGame. A zero Config is the mobile
	// setup: no mouse, the host's keyboard for text fields.
	Config backend.Config

	// Logger receives the host's errors. Nil logs nothing.
	Logger *slog.Logger
}

// callbacks mirrors struct gift_host_callbacks: two uint32 and eleven
// function pointers, 96 bytes on a 64 bit system, with no padding.
type callbacks struct {
	abiVersion uint32
	size       uint32

	initGL          uintptr
	layout          uintptr
	render          uintptr
	touch           uintptr
	lifecycle       uintptr
	textInputState  uintptr
	textInputEnded  uintptr
	keyboardChanged uintptr
	safeArea        uintptr
	text            uintptr
	key             uintptr
}

// The host's functions: from the host library through purego (layout A,
// [Run]) or from the gift_host_api table through cgo (layout C,
// gift_app_init in export.go).
var (
	hostRun               func(argc int32, argv **byte, cb *callbacks) int32
	hostRequestFrame      func()
	hostSetExplicitRender func(explicit int32)
	hostStartTextInput    func(text *byte, textLen, selStart, selEnd, caretX, caretY, caretW, caretH, generation int32)
	hostDismissTextInput  func()
)

var (
	errAlreadyRunning = errors.New("gift/sailfish/host: Run was called twice")
	errNotMainThread  = errors.New("gift/sailfish/host: Run must be called on the main goroutine, from main")
)

var (
	running      atomic.Bool
	theCallbacks callbacks // the host may keep a pointer to it
	logger       *slog.Logger

	// GL thread only.
	glInitialized               bool
	surfaceWidth, surfaceHeight int32

	// renderResult is what render returns from now on once it is not
	// renderOK: the program ended or failed.
	renderResult atomic.Int32
	logOnce      sync.Once
)

// Run loads the host library, hands it the main thread and returns the exit
// status of the application when the host's event loop ends. newApp is called
// once, on the goroutine that drives the App; see backend.NewGame.
//
// Run must be called from main, on the main goroutine: the package's init
// locked it to the main thread, which the host's toolkit needs for its event
// loop. An error is returned when the library cannot be loaded; the exit
// status is then 1.
func Run(newApp func() *gift.App, opts Options) (int, error) {
	if !running.CompareAndSwap(false, true) {
		return 1, errAlreadyRunning
	}
	if syscall.Gettid() != syscall.Getpid() {
		return 1, errNotMainThread
	}

	path, err := libraryPath(opts.Library)
	if err != nil {
		return 1, err
	}
	lib, err := purego.Dlopen(path, purego.RTLD_NOW|purego.RTLD_GLOBAL)
	if err != nil {
		return 1, fmt.Errorf("gift/sailfish/host: loading the host library %s: %w", path, err)
	}
	for name, fn := range map[string]any{
		"gift_host_run":                    &hostRun,
		"gift_host_request_frame":          &hostRequestFrame,
		"gift_host_set_explicit_rendering": &hostSetExplicitRender,
		"gift_host_start_text_input":       &hostStartTextInput,
		"gift_host_dismiss_text_input":     &hostDismissTextInput,
	} {
		if _, err := purego.Dlsym(lib, name); err != nil {
			return 1, fmt.Errorf("gift/sailfish/host: %s lacks %s: %w", path, name, err)
		}
		purego.RegisterLibFunc(fn, lib, name)
	}

	setupGame(newApp, opts)

	theCallbacks = callbacks{
		abiVersion:      abiVersion,
		size:            uint32(unsafe.Sizeof(callbacks{})),
		initGL:          purego.NewCallback(onInitGL),
		layout:          purego.NewCallback(onLayout),
		render:          purego.NewCallback(onRender),
		touch:           purego.NewCallback(onTouch),
		lifecycle:       purego.NewCallback(onLifecycle),
		textInputState:  purego.NewCallback(onTextInputState),
		textInputEnded:  purego.NewCallback(onTextInputEnded),
		keyboardChanged: purego.NewCallback(onKeyboardChanged),
		safeArea:        purego.NewCallback(onSafeArea),
		text:            purego.NewCallback(onText),
		key:             purego.NewCallback(onKey),
	}

	// argv in Go memory, NUL terminated and followed by NULL. The garbage
	// collector does not move it, and it stays reachable until the host
	// returns; the host may keep the pointers for as long.
	args := make([][]byte, len(os.Args))
	argv := make([]*byte, len(os.Args)+1)
	for i, a := range os.Args {
		args[i] = append([]byte(a), 0)
		argv[i] = &args[i][0]
	}
	status := hostRun(int32(len(os.Args)), &argv[0], &theCallbacks)
	runtime.KeepAlive(args)
	runtime.KeepAlive(argv)
	return int(status), nil
}

// Register records the application for layout C, where the program is a
// library (-buildmode=c-shared) the host's executable loads and starts with
// gift_app_init; see gift_host.h. Call it from an init function of package
// main: in a library, main never runs.
//
//	func init() { host.Register(app.New, host.Options{}) }
func Register(newApp func() *gift.App, opts Options) {
	registered.newApp = newApp
	registered.opts = opts
}

var registered struct {
	newApp func() *gift.App
	opts   Options
}

// setupGame creates the game and hands it to Ebitengine's host driven loop,
// once the host's functions are known.
func setupGame(newApp func() *gift.App, opts Options) {
	logger = opts.Logger
	g, ro := backend.NewGame(newApp, opts.Config)
	ebitenmobileview.SetRenderer(renderer{})
	ebitenmobileview.SetTextInputDriver(textInputDriver{})
	ebitenmobileview.SetGame(g, ro)
}

func libraryPath(p string) (string, error) {
	if p != "" {
		return p, nil
	}
	if p = os.Getenv("GIFT_HOST_LIBRARY"); p != "" {
		return p, nil
	}
	exe, err := os.Executable()
	if err != nil {
		return "", fmt.Errorf("gift/sailfish/host: locating the host library: %w", err)
	}
	return filepath.Join(filepath.Dir(exe), LibraryName), nil
}

// logError logs msg, with err unless it is nil, to the logger and, without
// one, to stderr: the host's log (the journal on a device) is all a tester
// sees of a failure.
func logError(msg string, err error) {
	if logger != nil {
		if err != nil {
			logger.Error("gift/sailfish/host: "+msg, slog.Any("err", err))
		} else {
			logger.Error("gift/sailfish/host: " + msg)
		}
		return
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "gift/sailfish/host:", msg+":", err)
	} else {
		fmt.Fprintln(os.Stderr, "gift/sailfish/host:", msg)
	}
}

// onInitGL is init_gl, called once per GL context. The first context needs
// nothing: Ebitengine sets itself up in the first render. A second call means
// the host lost the first context, and with it every texture, shader and
// buffer the program had. Ebitengine can restore them only from pixels it
// saved on the old context beforehand (SaveGPUResources), and its restore
// deletes the old object names, which in the context the host shares would be
// the host's objects; see gift_host.h, "GL context". So the program ends here,
// saying why, rather than draw garbage or delete the host's objects.
func onInitGL() int32 {
	if !glInitialized {
		glInitialized = true
		return 0
	}
	logError("the host's GL context was replaced: the textures, shaders and buffers of the program "+
		"are gone and cannot be restored, so the application ends; start it again "+
		"(the host is meant to keep its context, see gift_host.h)", nil)
	renderResult.Store(renderFailed)
	return 1
}

func onLayout(width, height, scale float64) {
	if scale <= 0 {
		scale = 1
	}
	// A Sailfish application fills the display, so the view is the display.
	ebitenmobileview.SetDisplayInfo(int(width*scale+0.5), int(height*scale+0.5), scale)
	ebitenmobileview.Layout(width, height)
}

func onRender(fbWidth, fbHeight int32) int32 {
	if r := renderResult.Load(); r != renderOK {
		return r
	}
	if fbWidth != surfaceWidth || fbHeight != surfaceHeight {
		surfaceWidth, surfaceHeight = fbWidth, fbHeight
		ebitenmobileview.SetSurfaceSize(int(fbWidth), int(fbHeight))
	}
	if err := ebitenmobileview.Update(); err != nil {
		// The program returning backend.Terminate (ebiten.Termination) is a
		// normal end: the host quits its event loop with status 0. The
		// patched Ebitengine returns it here rather than exit the process on
		// the host's render thread.
		if errors.Is(err, backend.Terminate) {
			renderResult.Store(renderEnded)
			logOnce.Do(func() {
				if logger != nil {
					logger.Info("gift/sailfish/host: the program ended")
				}
			})
			return renderEnded
		}
		renderResult.Store(renderFailed)
		logOnce.Do(func() { logError("the game ended with an error", err) })
		return renderFailed
	}
	return renderOK
}

func onTouch(id, phase int32, x, y float64) {
	if phase == ebitenmobileview.TouchPhaseCancelled {
		// gift hears a cancel and not a release; see backend.CancelTouches.
		backend.CancelTouches()
	}
	ebitenmobileview.UpdateTouchOnSailfish(int(id), int(phase), x, y)
}

func onLifecycle(active int32) {
	var err error
	if active != 0 {
		err = ebitenmobileview.Resume()
	} else {
		err = ebitenmobileview.Suspend()
	}
	if err != nil {
		logError("lifecycle", err)
	}
}

func onTextInputState(text *byte, textLen, selStart, selEnd, compStart, compEnd, generation int32) {
	ebitenmobileview.OnTextInputStateChanged(bytesToString(text, textLen),
		int(selStart), int(selEnd), int(compStart), int(compEnd), false, int(generation))
}

// bytesToString copies n bytes at p, which may hold NUL.
func bytesToString(p *byte, n int32) string {
	if p == nil || n <= 0 {
		return ""
	}
	return string(unsafe.Slice(p, n))
}

func onTextInputEnded() {
	ebitenmobileview.OnTextInputEndedByUser()
}

func onKeyboardChanged(visible, x, y, width, height int32) {
	ebitenmobileview.OnVirtualKeyboardChanged(visible != 0, int(x), int(y), int(width), int(height))
}

func onSafeArea(left, top, right, bottom float64) {
	backend.SetSafeArea(geom.Insets{Top: float32(top), Right: float32(right),
		Bottom: float32(bottom), Left: float32(left)})
}

func onText(utf8 *byte) {
	if s := unix.BytePtrToString(utf8); s != "" {
		ebitenmobileview.AppendRunesOnSailfish([]rune(s))
	}
}

// onKey is key. GIFT_KEY_* are the key numbers of UpdateKeyOnSailfish.
func onKey(key, pressed int32) {
	ebitenmobileview.UpdateKeyOnSailfish(int(key), pressed != 0)
}

// renderer is Ebitengine's view of the host's render loop.
type renderer struct{}

func (renderer) SetExplicitRenderingMode(explicit bool) {
	var v int32
	if explicit {
		v = 1
	}
	hostSetExplicitRender(v)
}

func (renderer) RequestRenderIfNeeded() { hostRequestFrame() }

// textInputDriver is Ebitengine's view of the host's input method.
type textInputDriver struct{}

func (textInputDriver) StartTextInput(text string, selStart, selEnd, caretX, caretY, caretW, caretH, generation int) {
	// The length travels with the text, which may hold NUL; the terminator
	// only keeps the pointer valid for an empty text.
	b := append([]byte(text), 0)
	hostStartTextInput(&b[0], int32(len(text)), int32(selStart), int32(selEnd),
		int32(caretX), int32(caretY), int32(caretW), int32(caretH), int32(generation))
	runtime.KeepAlive(b)
}

func (textInputDriver) DismissTextInput() { hostDismissTextInput() }
