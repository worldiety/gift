//go:build windows

package clipboard

import (
	"fmt"
	"log/slog"
	"runtime"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// This file is the Windows half. Like macOS, Windows has a clipboard that
// holds the bytes itself: the text is handed over as a block of global
// memory that the system owns from then on, so there is no thread, no event
// loop and no ownership to defend, and copied text survives the program.
//
// The calls are the ones every Win32 program makes:
//
//	OpenClipboard(NULL)
//	EmptyClipboard()
//	SetClipboardData(CF_UNICODETEXT, hglobal)
//	GetClipboardData(CF_UNICODETEXT)
//	CloseClipboard()
//
// through user32 and kernel32, loaded with [windows.NewLazySystemDLL] as the
// drop layer of backend/ebiten does it. No cgo and no purego.
//
// # Opening
//
// The clipboard is one lock for the whole session: while another program has
// it open, OpenClipboard fails. Password managers, clipboard history and
// remote desktop sessions open it for a moment after every change, so a paste
// right after a copy in another program can meet that moment. The open is
// therefore retried for [openWait] before it gives up. That bound sits well
// inside what [ui.Clipboard] allows a call to block.
//
// OpenClipboard records the opening thread, and CloseClipboard has to come
// from the same one, so every call locks its goroutine to its OS thread for
// the time the clipboard is open.
//
// The clipboard is opened without an owner window. Its documentation warns
// that SetClipboardData then fails, but that is about delayed rendering, which
// needs a window to send WM_RENDERFORMAT to; data handed over in full, as here,
// is accepted, and the common Go clipboard packages have done it this way for
// years. A window of this package's own would have to pump messages, or
// another program's EmptyClipboard would hang on the WM_DESTROYCLIPBOARD sent
// to it.
//
// # Line breaks
//
// Windows separates lines with CR LF and gift with LF. A copy turns every LF
// into CR LF, so a classic edit control shows the lines, and a paste turns
// CR LF back into LF, so a copy and a paste give back what was copied.

var (
	winUser32   = windows.NewLazySystemDLL("user32.dll")
	winKernel32 = windows.NewLazySystemDLL("kernel32.dll")

	procOpenClipboard              = winUser32.NewProc("OpenClipboard")
	procCloseClipboard             = winUser32.NewProc("CloseClipboard")
	procEmptyClipboard             = winUser32.NewProc("EmptyClipboard")
	procGetClipboardData           = winUser32.NewProc("GetClipboardData")
	procSetClipboardData           = winUser32.NewProc("SetClipboardData")
	procIsClipboardFormatAvailable = winUser32.NewProc("IsClipboardFormatAvailable")
	procGlobalAlloc                = winKernel32.NewProc("GlobalAlloc")
	procGlobalFree                 = winKernel32.NewProc("GlobalFree")
	procGlobalLock                 = winKernel32.NewProc("GlobalLock")
	procGlobalUnlock               = winKernel32.NewProc("GlobalUnlock")
	procGlobalSize                 = winKernel32.NewProc("GlobalSize")
)

const (
	// cfUnicodeText is CF_UNICODETEXT: UTF-16, terminated by a NUL. Windows
	// derives CF_TEXT and CF_OEMTEXT from it for programs that ask for those.
	cfUnicodeText = 13

	// gmemMoveable is GMEM_MOVEABLE, which SetClipboardData requires.
	gmemMoveable = 0x0002
)

// openWait is how long a call waits for another program to close the
// clipboard, and openRetry how often it asks in that time.
const (
	openWait  = 250 * time.Millisecond
	openRetry = 5 * time.Millisecond
)

type winPlatform struct{}

// openPlatform is the constructor the portable half calls. See [platform].
func openPlatform(log *slog.Logger) (platform, error) {
	for _, p := range []*windows.LazyProc{procOpenClipboard, procCloseClipboard, procEmptyClipboard,
		procGetClipboardData, procSetClipboardData, procIsClipboardFormatAvailable,
		procGlobalAlloc, procGlobalFree, procGlobalLock, procGlobalUnlock, procGlobalSize} {
		if err := p.Find(); err != nil {
			return nil, fmt.Errorf("%w: %w", ErrUnsupported, err)
		}
	}
	return winPlatform{}, nil
}

// open opens the clipboard, waiting up to [openWait] for another program to
// close it. The caller has locked its OS thread and calls CloseClipboard on
// it when open succeeded.
func (winPlatform) open() error {
	deadline := time.Now().Add(openWait)
	for {
		r, _, err := procOpenClipboard.Call(0)
		if r != 0 {
			return nil
		}
		if time.Now().After(deadline) {
			return fmt.Errorf("gift/clipboard: another program keeps the clipboard open: OpenClipboard: %w", err)
		}
		time.Sleep(openRetry)
	}
}

func (w winPlatform) text() (string, bool, error) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	if err := w.open(); err != nil {
		return "", false, err
	}
	defer procCloseClipboard.Call()

	// No text: an image, files, or nothing at all, which are all "nothing to
	// paste". Asked inside the open clipboard, so that nobody can change it
	// between the question and GetClipboardData.
	if r, _, _ := procIsClipboardFormatAvailable.Call(cfUnicodeText); r == 0 {
		return "", false, nil
	}
	h, _, err := procGetClipboardData.Call(cfUnicodeText)
	if h == 0 {
		return "", false, fmt.Errorf("gift/clipboard: GetClipboardData: %w", err)
	}
	p, _, err := procGlobalLock.Call(h)
	if p == 0 {
		return "", false, fmt.Errorf("gift/clipboard: GlobalLock: %w", err)
	}
	defer procGlobalUnlock.Call(h)
	size, _, _ := procGlobalSize.Call(h)

	// Memory Windows owns, locked: not a Go pointer, so no rule of
	// unsafe.Pointer is bent by reading it. See backend/ebiten/drop_windows.go.
	units := unsafe.Slice((*uint16)(*(*unsafe.Pointer)(unsafe.Pointer(&p))), size/2)
	return decodeWindowsText(units), true, nil
}

func (w winPlatform) setText(s string) error {
	units, err := encodeWindowsText(s)
	if err != nil {
		return err
	}
	n := uintptr(len(units)) * 2
	h, _, err := procGlobalAlloc.Call(gmemMoveable, n)
	if h == 0 {
		return fmt.Errorf("gift/clipboard: GlobalAlloc of %d bytes: %w", n, err)
	}
	// Until SetClipboardData succeeds the memory is ours to free.
	owned := false
	defer func() {
		if !owned {
			procGlobalFree.Call(h)
		}
	}()
	p, _, err := procGlobalLock.Call(h)
	if p == 0 {
		return fmt.Errorf("gift/clipboard: GlobalLock: %w", err)
	}
	copy(unsafe.Slice((*uint16)(*(*unsafe.Pointer)(unsafe.Pointer(&p))), len(units)), units)
	procGlobalUnlock.Call(h)

	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := w.open(); err != nil {
		return err
	}
	defer procCloseClipboard.Call()

	if r, _, err := procEmptyClipboard.Call(); r == 0 {
		return fmt.Errorf("gift/clipboard: EmptyClipboard: %w", err)
	}
	if r, _, err := procSetClipboardData.Call(cfUnicodeText, h); r == 0 {
		return fmt.Errorf("gift/clipboard: SetClipboardData: %w", err)
	}
	owned = true
	return nil
}
