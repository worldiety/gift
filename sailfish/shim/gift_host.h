/*
 * gift_host.h - the C ABI between a gift program and the native host that
 * embeds it on SailfishOS (or any Linux system whose window belongs to a
 * native toolkit).
 *
 * Who is who
 * ----------
 * The *program* is the gift application, written in Go. The *host* is C or
 * C++ (headless EGL for tests, Qt Quick / Silica on a device) and owns the
 * window, the OpenGL ES context, the frame loop, the input method and the
 * lifecycle. The program owns nothing but its state: it draws when the host
 * calls render and reacts to what the host reports.
 *
 * Two layouts put them into one process; the calls are the same in both,
 * only who loads whom differs.
 *
 * Layout C (Sailfish OS packages): the host is the executable. Harbour wants
 * /usr/bin/<app> to be a glibc program exporting main (for the launcher's
 * booster), so the executable is the Qt launcher and the program is a Go
 * library built with -buildmode=c-shared. The launcher's main dlopens it,
 * passes the host's functions as a gift_host_api table to gift_app_init,
 * which fills in the callbacks, and then runs gift_host_run itself:
 *
 *   host (C++, main thread)              program (Go, c-shared library)
 *   -----------------------              ------------------------------
 *   dlopen(libgiftapp.so)          --->  Go runtime starts
 *   gift_app_init(&api, &cb)       --->  keeps api, fills cb
 *   gift_host_run(argc, argv, &cb)       (in the host; see below)
 *
 * Layout A (tests, quick iteration): the program is the executable, built
 * without cgo. Its main goroutine runs on the process's main thread (package
 * sailfish/host locks it there in an init function); it dlopens the host as
 * a library, libgifthost.so, and calls gift_host_run on the main thread.
 *
 * In both, gift_host_run owns the event loop and returns only when the
 * application ends:
 *
 *        cb.layout            <------    view size / scale changed
 *        cb.lifecycle         <------    application (in)active
 *        cb.init_gl           <------    GL thread, context current
 *        cb.render            <------    GL thread, target FBO bound
 *        cb.touch             <------    touch points
 *        cb.text_input_state  <------    input method edited its buffer
 *        cb.key               <------    Enter and other keys
 *   gift_host_request_frame() ------>    schedule a render
 *   gift_host_start_text_input() --->    show the keyboard
 *   gift_host_dismiss_text_input() ->    hide the keyboard
 *
 * (In layout C the program calls the gift_host_* functions through the
 * gift_host_api table rather than by name.)
 *
 * Units
 * -----
 * Logical pixels are device independent pixels: a Sailfish "Theme.pixelRatio"
 * of 2 means one logical pixel is two physical ones. Positions are relative to
 * the top-left corner of the view. Text offsets are in UTF-16 code units, as
 * Qt's QInputMethodEvent and Android's EditText count them. Strings are UTF-8;
 * the text of an input method buffer comes with its length in bytes (it may
 * hold U+0000), other strings are NUL terminated.
 *
 * Threads
 * -------
 * GL thread: the thread on which the host's GL context is current. It may be
 *   the main thread (a single threaded render loop) or a render thread of its
 *   own (Qt Quick's threaded render loop: QSGRenderThread). init_gl and render
 *   are called only on it, one call at a time. Should the host move its
 *   context to another thread (Qt may restart its render thread), it renders
 *   on with the same context there, without init_gl: the program's objects
 *   belong to the context, not the thread.
 * Any thread: every other callback may be called from any thread, also
 *   concurrently with render; the program synchronises. Hosts should still
 *   call them from their UI thread, in event order.
 * Functions the program calls (gift_host_*) may be called from any thread,
 *   including the GL thread from within render, and at any time after the
 *   library was loaded, also before gift_host_run (the host records what was
 *   asked). The host marshals them to its UI thread (Qt:
 *   QMetaObject::invokeMethod with Qt::QueuedConnection). They must not
 *   block on the GL thread.
 *
 * GL context
 * ----------
 * The program draws with the host's context, shares it with the host's own
 * rendering and keeps its textures, shaders and buffers in it. The host keeps
 * that context for as long as the application runs, also while it is hidden,
 * minimised or the screen is off (Qt: QQuickWindow::setPersistentOpenGLContext
 * and setPersistentSceneGraph, both true; Qt Quick's default drops the context
 * when the window is hidden, and Silica keeps that default).
 *
 * A context that is lost anyway cannot be recovered: Ebitengine v2.10.5 (the
 * mobile path gift renders with) restores its textures only from pixels it
 * saved beforehand (SaveGPUResources plus one more frame on the old context),
 * and its restore deletes the names of its old objects in the new context,
 * which in a context shared with the host would delete the host's objects. So
 * init_gl is called once per context, a second call means the program's GPU
 * state is gone, and the program answers it with a nonzero result after
 * logging why; the host then quits (status 1), and the user starts the
 * application again. A new render thread with the same context is no loss:
 * the host does not call init_gl for it.
 *
 * GL state
 * --------
 * render draws into the framebuffer object bound to GL_FRAMEBUFFER when it is
 * called (0 for a window surface, the item's FBO for a
 * QQuickFramebufferObject). The program re-reads GL_FRAMEBUFFER_BINDING and
 * forgets every cached binding at the start of each frame, so the host may
 * use the context in between and may recreate its FBO on a resize. The
 * program's objects (textures, programs, its vertex array and buffers) stay
 * from frame to frame; the host may unbind them but never deletes them, as
 * the program never deletes the host's. The program binds its vertex array
 * and buffers again at the start of each frame. The host
 * must hand over a context in the default state for everything the program
 * does not set itself: blending, scissor test, viewport, program, VAO and
 * buffers are set; depth test, stencil test, face culling, the color mask
 * and the pixel store alignment are not and must be at their defaults (Qt:
 * QQuickWindow::resetOpenGLState() before render). After render the state is
 * the program's; Qt hosts call resetOpenGLState() again before drawing
 * themselves. The host swaps buffers; the program never does.
 *
 * Version
 * -------
 * The callbacks struct starts with the ABI version and its own size so that a
 * host built against an older header can still be loaded: a host reads only
 * the fields within cb->size.
 */
#ifndef GIFT_HOST_H
#define GIFT_HOST_H

#include <stdint.h>

#ifdef __cplusplus
extern "C" {
#endif

/* 2: text_input_state with the text's length, render's result codes, key. */
#define GIFT_HOST_ABI_VERSION 2

/* Phases of gift_host_callbacks.touch. */
enum {
    GIFT_TOUCH_BEGAN = 0,
    GIFT_TOUCH_MOVED = 1,
    GIFT_TOUCH_ENDED = 2,
    GIFT_TOUCH_CANCELLED = 3 /* the system took the touch over (an edge swipe) */
};

/* Results of gift_host_callbacks.render. */
enum {
    GIFT_RENDER_OK = 0,     /* go on */
    GIFT_RENDER_FAILED = 1, /* the program failed, after logging why: the host quits with status 1 */
    GIFT_RENDER_ENDED = 2   /* the program ended normally: the host quits with status 0 */
};

/* Keys of gift_host_callbacks.key. */
enum {
    GIFT_KEY_ENTER = 1,
    GIFT_KEY_BACKSPACE = 2,
    GIFT_KEY_DELETE = 3,
    GIFT_KEY_TAB = 4,
    GIFT_KEY_ESCAPE = 5,
    GIFT_KEY_LEFT = 6,
    GIFT_KEY_RIGHT = 7,
    GIFT_KEY_UP = 8,
    GIFT_KEY_DOWN = 9,
    GIFT_KEY_HOME = 10,
    GIFT_KEY_END = 11,
    GIFT_KEY_PAGE_UP = 12,
    GIFT_KEY_PAGE_DOWN = 13,
    GIFT_KEY_SPACE = 14
};

typedef struct gift_host_callbacks {
    /* GIFT_HOST_ABI_VERSION of the program. */
    uint32_t abi_version;
    /* sizeof(gift_host_callbacks) in the program. */
    uint32_t size;

    /* GL thread, context current. Called once per context, before the first
     * render with it. Returns 0 on success; nonzero means the program cannot
     * render with this context, after logging why, and the host quits. A
     * second call means the first context was lost, which the program does
     * not survive (see "GL context" above). */
    int32_t (*init_gl)(void);

    /* Any thread. The view's size in logical pixels and the number of
     * physical pixels per logical pixel. Called before the first render and
     * whenever one of them changes. */
    void (*layout)(double width, double height, double scale);

    /* GL thread, context current, target framebuffer bound. Draws one frame
     * of fb_width x fb_height physical pixels into the bound framebuffer.
     * Returns GIFT_RENDER_OK normally, GIFT_RENDER_ENDED when the program has
     * ended (the host then quits its event loop with status 0) and
     * GIFT_RENDER_FAILED (or any other value) when it failed, after logging
     * why (the host quits with status 1). */
    int32_t (*render)(int32_t fb_width, int32_t fb_height);

    /* Any thread. One touch point; id is stable from BEGAN to ENDED or
     * CANCELLED. x and y are in logical pixels. */
    void (*touch)(int32_t id, int32_t phase, double x, double y);

    /* Any thread. 1 when the application became active (foreground, screen
     * on), 0 when it became inactive (covered, minimised to a cover, screen
     * off). An inactive program renders nothing and pauses its audio. */
    void (*lifecycle)(int32_t active);

    /* Any thread. The input method changed the text buffer seeded by
     * gift_host_start_text_input: its whole content, the selection and the
     * composing (preedit) range, in UTF-16 units; the composing range is
     * -1, -1 when nothing is being composed. generation is the generation of
     * the gift_host_start_text_input the buffer was seeded by. text holds
     * text_len bytes of UTF-8, not NUL terminated; it is copied before the
     * call returns. */
    void (*text_input_state)(const char *text, int32_t text_len, int32_t selection_start, int32_t selection_end,
                             int32_t composing_start, int32_t composing_end, int32_t generation);

    /* Any thread. The user put the keyboard away (Sailfish: swiped it down);
     * the program takes the focus from the text field. */
    void (*text_input_ended)(void);

    /* Any thread. Whether the keyboard is shown and the region of the view it
     * leaves visible, in physical pixels. */
    void (*keyboard_changed)(int32_t visible, int32_t x, int32_t y, int32_t width, int32_t height);

    /* Any thread. The insets of the view that system UI covers (a notch, the
     * rounded corners, a status area), in logical pixels. */
    void (*safe_area)(double left, double top, double right, double bottom);

    /* Any thread. Characters typed outside a text input session, for
     * instance on a hardware keyboard. UTF-8, copied before the call
     * returns. */
    void (*text)(const char *utf8);

    /* Any thread. A key went down (pressed 1) or up (pressed 0); key is one of
     * GIFT_KEY_*. During a text input session the host sends Enter here, and
     * not as a line break into the buffer, so that a single line field can
     * submit; the keys the buffer handles (Backspace, Delete, Left, Right,
     * Home, End) edit the buffer and are reported by text_input_state.
     * Outside a session the keys come from a hardware keyboard; a space is
     * both a key and text. Auto-repeated presses are not reported: the
     * program repeats a held key itself. */
    void (*key)(int32_t key, int32_t pressed);
} gift_host_callbacks;

/* ---- Implemented by the host -------------------------------------------- */

/* Runs the application and returns its exit status. Called once, on the
 * process's main thread. argv is the program's argument vector (argv[argc] is
 * NULL); the host may consume its own options (Qt's -platform, ...). cb stays
 * valid until gift_host_run returns; the host may keep the pointer. */
int32_t gift_host_run(int32_t argc, char **argv, const gift_host_callbacks *cb);

/* Any thread. Asks for one more render. Hosts that render continuously while
 * the application is active may treat it as a no-op unless explicit
 * rendering is on (see below). */
void gift_host_request_frame(void);

/* Any thread. explicit != 0: render only after gift_host_request_frame and
 * after input; explicit == 0: render continuously (every vsync) while active.
 * The default is continuous. */
void gift_host_set_explicit_rendering(int32_t explicit_rendering);

/* Any thread. Shows the keyboard for a text field: seeds the input method's
 * buffer with text and the selection (UTF-16 units) and reports caret_* (in
 * physical pixels) as the cursor rectangle (Qt: Qt::ImCursorRectangle).
 * States the host reports for this buffer carry generation back. text holds
 * text_len bytes of UTF-8, not NUL terminated, and is owned by the caller: the
 * host copies it before returning. Calling it again while the keyboard is
 * shown reseeds the buffer; a host may keep what its buffer holds when the
 * seed equals it (the input method's word in progress, its preedit, then
 * survives the reseed), but then reports the buffer under the new generation
 * at once if the program has not seen it in that form. */
void gift_host_start_text_input(const char *text, int32_t text_len, int32_t selection_start, int32_t selection_end,
                                int32_t caret_x, int32_t caret_y, int32_t caret_width, int32_t caret_height,
                                int32_t generation);

/* Any thread. Hides the keyboard and drops the buffer's content. */
void gift_host_dismiss_text_input(void);

/* ---- Layout C: the host is the executable ---------------------------------- */

/* 2: start_text_input with the text's length. */
#define GIFT_HOST_API_VERSION 2

/* The gift_host_* functions above, as the host hands them to the program. */
typedef struct gift_host_api {
    /* GIFT_HOST_API_VERSION of the host. */
    uint32_t abi_version;
    /* sizeof(gift_host_api) in the host; the program reads only the fields
     * within it. */
    uint32_t size;

    void (*request_frame)(void);
    void (*set_explicit_rendering)(int32_t explicit_rendering);
    void (*start_text_input)(const char *text, int32_t text_len, int32_t selection_start, int32_t selection_end,
                             int32_t caret_x, int32_t caret_y, int32_t caret_width, int32_t caret_height,
                             int32_t generation);
    void (*dismiss_text_input)(void);
} gift_host_api;

/* ---- Implemented by the program (layout C) ----------------------------------- */

/* Called once, on the host's main thread, before gift_host_run. host stays
 * valid until the process ends; the program keeps it and may call its
 * functions from then on, from any thread. The program fills in cb, its
 * abi_version and size included, and the host passes it to gift_host_run.
 * Returns 0 on success; nonzero after logging why the program cannot run. */
int32_t gift_app_init(const gift_host_api *host, gift_host_callbacks *cb);

/* The name of the program's library in layout C. */
#define GIFT_APP_LIBRARY "libgiftapp.so"

#ifdef __cplusplus
}
#endif

#endif /* GIFT_HOST_H */
