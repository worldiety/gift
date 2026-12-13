//go:build linux && sailfish && cgo

package host

// The C half of layout C (see export.go). The helpers are defined here
// because a file with //export may only declare in its preamble.

/*
#cgo CFLAGS: -I${SRCDIR}/../shim
#include "gift_host.h"

extern int32_t giftInitGL(void);
extern void giftLayout(double width, double height, double scale);
extern int32_t giftRender(int32_t fbWidth, int32_t fbHeight);
extern void giftTouch(int32_t id, int32_t phase, double x, double y);
extern void giftLifecycle(int32_t active);
extern void giftTextInputState(char *text, int32_t textLen, int32_t selStart, int32_t selEnd, int32_t compStart,
                               int32_t compEnd, int32_t generation);
extern void giftTextInputEnded(void);
extern void giftKeyboardChanged(int32_t visible, int32_t x, int32_t y, int32_t width, int32_t height);
extern void giftSafeArea(double left, double top, double right, double bottom);
extern void giftText(char *utf8);
extern void giftKey(int32_t key, int32_t pressed);

static void gift_fill_callbacks(gift_host_callbacks *cb) {
	cb->abi_version = GIFT_HOST_ABI_VERSION;
	cb->size = sizeof(*cb);
	cb->init_gl = giftInitGL;
	cb->layout = giftLayout;
	cb->render = giftRender;
	cb->touch = giftTouch;
	cb->lifecycle = giftLifecycle;
	// cgo exports char *; the ABI promises const char *, which is the same
	// pointer the program only reads.
	cb->text_input_state =
		(void (*)(const char *, int32_t, int32_t, int32_t, int32_t, int32_t, int32_t))giftTextInputState;
	cb->text_input_ended = giftTextInputEnded;
	cb->keyboard_changed = giftKeyboardChanged;
	cb->safe_area = giftSafeArea;
	cb->text = (void (*)(const char *))giftText;
	cb->key = giftKey;
}

static void gift_api_request_frame(const gift_host_api *h) { h->request_frame(); }
static void gift_api_set_explicit_rendering(const gift_host_api *h, int32_t e) { h->set_explicit_rendering(e); }
static void gift_api_start_text_input(const gift_host_api *h, const char *text, int32_t len, int32_t s, int32_t e,
                                      int32_t cx, int32_t cy, int32_t cw, int32_t ch, int32_t generation) {
	h->start_text_input(text, len, s, e, cx, cy, cw, ch, generation);
}
static void gift_api_dismiss_text_input(const gift_host_api *h) { h->dismiss_text_input(); }
*/
import "C"

import (
	"fmt"
	"os"
	"unsafe"
)

// theAPI is the host's table; it stays valid until the process ends.
var theAPI *C.gift_host_api

// initLibrary is gift_app_init: it binds the host's functions, sets up the
// registered application and fills in the callbacks.
func initLibrary(apiPtr, cbPtr unsafe.Pointer) int32 {
	api := (*C.gift_host_api)(apiPtr)
	cb := (*C.gift_host_callbacks)(cbPtr)
	if api == nil || cb == nil {
		fmt.Fprintln(os.Stderr, "gift/sailfish/host: gift_app_init without a host table or callbacks")
		return 1
	}
	if api.abi_version != C.GIFT_HOST_API_VERSION || uintptr(api.size) < unsafe.Sizeof(*api) {
		fmt.Fprintf(os.Stderr, "gift/sailfish/host: host table version %d, %d bytes; want %d, %d bytes\n",
			api.abi_version, api.size, C.GIFT_HOST_API_VERSION, unsafe.Sizeof(*api))
		return 1
	}
	if registered.newApp == nil {
		fmt.Fprintln(os.Stderr, "gift/sailfish/host: no application; call host.Register from an init function of package main")
		return 1
	}
	theAPI = api
	hostRequestFrame = func() { C.gift_api_request_frame(theAPI) }
	hostSetExplicitRender = func(explicit int32) { C.gift_api_set_explicit_rendering(theAPI, C.int32_t(explicit)) }
	hostStartTextInput = func(text *byte, textLen, selStart, selEnd, caretX, caretY, caretW, caretH, generation int32) {
		C.gift_api_start_text_input(theAPI, (*C.char)(unsafe.Pointer(text)), C.int32_t(textLen), C.int32_t(selStart),
			C.int32_t(selEnd), C.int32_t(caretX), C.int32_t(caretY), C.int32_t(caretW), C.int32_t(caretH),
			C.int32_t(generation))
	}
	hostDismissTextInput = func() { C.gift_api_dismiss_text_input(theAPI) }

	setupGame(registered.newApp, registered.opts)
	C.gift_fill_callbacks(cb)
	return 0
}
