//go:build linux && sailfish && cgo

package host

// Layout C: the program is a library (-buildmode=c-shared) and these are its
// exported functions, gift_app_init and the callbacks it hands the host. See
// gift_host.h and cabi.go.

/*
#include <stdint.h>
*/
import "C"

import (
	"unsafe"
)

//export gift_app_init
func gift_app_init(api, cb unsafe.Pointer) C.int32_t {
	return C.int32_t(initLibrary(api, cb))
}

//export giftInitGL
func giftInitGL() C.int32_t { return C.int32_t(onInitGL()) }

//export giftLayout
func giftLayout(width, height, scale C.double) {
	onLayout(float64(width), float64(height), float64(scale))
}

//export giftRender
func giftRender(fbWidth, fbHeight C.int32_t) C.int32_t {
	return C.int32_t(onRender(int32(fbWidth), int32(fbHeight)))
}

//export giftTouch
func giftTouch(id, phase C.int32_t, x, y C.double) {
	onTouch(int32(id), int32(phase), float64(x), float64(y))
}

//export giftLifecycle
func giftLifecycle(active C.int32_t) { onLifecycle(int32(active)) }

//export giftTextInputState
func giftTextInputState(text *C.char, textLen, selStart, selEnd, compStart, compEnd, generation C.int32_t) {
	onTextInputState((*byte)(unsafe.Pointer(text)), int32(textLen), int32(selStart), int32(selEnd),
		int32(compStart), int32(compEnd), int32(generation))
}

//export giftTextInputEnded
func giftTextInputEnded() { onTextInputEnded() }

//export giftKeyboardChanged
func giftKeyboardChanged(visible, x, y, width, height C.int32_t) {
	onKeyboardChanged(int32(visible), int32(x), int32(y), int32(width), int32(height))
}

//export giftSafeArea
func giftSafeArea(left, top, right, bottom C.double) {
	onSafeArea(float64(left), float64(top), float64(right), float64(bottom))
}

//export giftText
func giftText(utf8 *C.char) { onText((*byte)(unsafe.Pointer(utf8))) }

//export giftKey
func giftKey(key, pressed C.int32_t) { onKey(int32(key), int32(pressed)) }
