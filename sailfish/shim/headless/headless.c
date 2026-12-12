/*
 * headless.c - a gift host without a window, for tests: it implements
 * gift_host.h on an EGL pbuffer (or surfaceless) OpenGL ES 3 context, renders
 * a fixed number of frames into a framebuffer object of its own, replays a
 * script of touches and input method events between them, and writes frames
 * as PNG files.
 *
 * By default it renders on a thread of its own, as Qt Quick's threaded render
 * loop does, while touches and input method events come from the main thread.
 *
 * Configuration, all through the environment:
 *   GIFT_HEADLESS_OUT       output directory for frame_NNNN.png (default: frames)
 *   GIFT_HEADLESS_SIZE      logical view size WxH (default: 540x1080)
 *   GIFT_HEADLESS_SCALE     physical pixels per logical pixel (default: 2)
 *   GIFT_HEADLESS_FRAMES    number of frames to render (default: 120)
 *   GIFT_HEADLESS_SAVE      frames to save: "all", "every:N" or a comma list
 *                           (default: every:10, and always the last frame)
 *   GIFT_HEADLESS_THREADED  1: render thread (default), 0: main thread
 *   GIFT_HEADLESS_INTERVAL  milliseconds between frames (default: 16)
 *   GIFT_HEADLESS_SCRIPT    events, separated by ';', each at a frame F:
 *                             tap@F:X,Y      touch down at F, up at F+3 (logical px)
 *                             text@F:STRING  the input method composes STRING at F
 *                                            and commits it at F+2
 *                             key@F:NAME     a key down at F, up at F+1 (NAME: enter,
 *                                            backspace, tab, escape, space)
 *                             hidekb@F       the user puts the keyboard away
 *                             inactive@F / active@F
 *                             newctx@F       the GL context is lost: a new one is
 *                                            made and init_gl called again, which a
 *                                            gift program refuses (gift_host.h)
 *
 * Copyright the gift authors. BSD-2-Clause.
 */
#define _GNU_SOURCE
#include <EGL/egl.h>
#include <EGL/eglext.h>
#include <GLES3/gl3.h>
#include <errno.h>
#include <png.h>
#include <pthread.h>
#include <stdarg.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <sys/stat.h>
#include <sys/syscall.h>
#include <time.h>
#include <unistd.h>

#include "../gift_host.h"

#define LOG(...) do { fprintf(stderr, "[headless] " __VA_ARGS__); fputc('\n', stderr); } while (0)

/* ---- configuration ------------------------------------------------------ */

enum { EV_TAP_DOWN, EV_TAP_UP, EV_COMPOSE, EV_COMMIT, EV_HIDEKB, EV_ACTIVE, EV_INACTIVE, EV_KEY_DOWN, EV_KEY_UP,
       EV_NEWCTX };

static int key_by_name(const char *name) {
    if (!strcmp(name, "enter")) return GIFT_KEY_ENTER;
    if (!strcmp(name, "backspace")) return GIFT_KEY_BACKSPACE;
    if (!strcmp(name, "tab")) return GIFT_KEY_TAB;
    if (!strcmp(name, "escape")) return GIFT_KEY_ESCAPE;
    if (!strcmp(name, "space")) return GIFT_KEY_SPACE;
    return 0;
}

typedef struct {
    int frame;
    int kind;
    double x, y;
    char *text;
} event;

static struct {
    const char *out;
    double width, height, scale;
    int fb_width, fb_height;
    int frames;
    int save_every;      /* 0: use save_list */
    int save_all;
    int *save_list;
    int save_count;
    int threaded;
    int interval_ms;
    event *events;
    int event_count;
} cfg;

static const gift_host_callbacks *cb;

static int getenv_int(const char *name, int def) {
    const char *v = getenv(name);
    return v && *v ? atoi(v) : def;
}

static void add_event(int frame, int kind, double x, double y, const char *text) {
    cfg.events = realloc(cfg.events, sizeof(event) * (cfg.event_count + 1));
    event *e = &cfg.events[cfg.event_count++];
    e->frame = frame;
    e->kind = kind;
    e->x = x;
    e->y = y;
    e->text = text ? strdup(text) : NULL;
}

static void parse_script(const char *script) {
    if (!script) return;
    char *s = strdup(script), *save = NULL;
    for (char *tok = strtok_r(s, ";", &save); tok; tok = strtok_r(NULL, ";", &save)) {
        int f;
        double x, y;
        char *at = strchr(tok, '@');
        if (!at) { LOG("script: ignoring '%s'", tok); continue; }
        *at = 0;
        const char *verb = tok, *arg = at + 1;
        if (!strcmp(verb, "tap") && sscanf(arg, "%d:%lf,%lf", &f, &x, &y) == 3) {
            add_event(f, EV_TAP_DOWN, x, y, NULL);
            add_event(f + 3, EV_TAP_UP, x, y, NULL);
        } else if (!strcmp(verb, "text") && sscanf(arg, "%d:", &f) == 1) {
            const char *t = strchr(arg, ':') + 1;
            add_event(f, EV_COMPOSE, 0, 0, t);
            add_event(f + 2, EV_COMMIT, 0, 0, t);
        } else if (!strcmp(verb, "key") && sscanf(arg, "%d:", &f) == 1 && key_by_name(strchr(arg, ':') + 1)) {
            const int k = key_by_name(strchr(arg, ':') + 1);
            add_event(f, EV_KEY_DOWN, k, 0, NULL);
            add_event(f + 1, EV_KEY_UP, k, 0, NULL);
        } else if (!strcmp(verb, "newctx") && sscanf(arg, "%d", &f) == 1) {
            add_event(f, EV_NEWCTX, 0, 0, NULL);
        } else if (!strcmp(verb, "hidekb") && sscanf(arg, "%d", &f) == 1) {
            add_event(f, EV_HIDEKB, 0, 0, NULL);
        } else if (!strcmp(verb, "active") && sscanf(arg, "%d", &f) == 1) {
            add_event(f, EV_ACTIVE, 0, 0, NULL);
        } else if (!strcmp(verb, "inactive") && sscanf(arg, "%d", &f) == 1) {
            add_event(f, EV_INACTIVE, 0, 0, NULL);
        } else {
            LOG("script: ignoring '%s@%s'", verb, arg);
        }
    }
    free(s);
}

static void configure(void) {
    cfg.out = getenv("GIFT_HEADLESS_OUT");
    if (!cfg.out || !*cfg.out) cfg.out = "frames";
    cfg.width = 540;
    cfg.height = 1080;
    const char *size = getenv("GIFT_HEADLESS_SIZE");
    if (size) sscanf(size, "%lfx%lf", &cfg.width, &cfg.height);
    const char *scale = getenv("GIFT_HEADLESS_SCALE");
    cfg.scale = scale && *scale ? atof(scale) : 2.0;
    cfg.fb_width = (int)(cfg.width * cfg.scale + 0.5);
    cfg.fb_height = (int)(cfg.height * cfg.scale + 0.5);
    cfg.frames = getenv_int("GIFT_HEADLESS_FRAMES", 120);
    cfg.threaded = getenv_int("GIFT_HEADLESS_THREADED", 1);
    cfg.interval_ms = getenv_int("GIFT_HEADLESS_INTERVAL", 16);
    cfg.save_every = 10;
    const char *save = getenv("GIFT_HEADLESS_SAVE");
    if (save && !strcmp(save, "all")) {
        cfg.save_all = 1;
    } else if (save && !strncmp(save, "every:", 6)) {
        cfg.save_every = atoi(save + 6);
    } else if (save && *save) {
        cfg.save_every = 0;
        char *s = strdup(save), *sv = NULL;
        for (char *tok = strtok_r(s, ",", &sv); tok; tok = strtok_r(NULL, ",", &sv)) {
            cfg.save_list = realloc(cfg.save_list, sizeof(int) * (cfg.save_count + 1));
            cfg.save_list[cfg.save_count++] = atoi(tok);
        }
        free(s);
    }
    parse_script(getenv("GIFT_HEADLESS_SCRIPT"));
}

static int should_save(int frame) {
    if (cfg.save_all || frame == cfg.frames - 1) return 1;
    if (cfg.save_every > 0) return frame % cfg.save_every == 0;
    for (int i = 0; i < cfg.save_count; i++)
        if (cfg.save_list[i] == frame) return 1;
    return 0;
}

static long tid(void) { return (long)syscall(SYS_gettid); }

/* ---- what the program asks for (any thread) ------------------------------ */

static pthread_mutex_t ime_mu = PTHREAD_MUTEX_INITIALIZER;
static int ime_active;
static int ime_generation;
static char *ime_text;
static int ime_text_len;
static int frames_requested;
static int explicit_rendering;

void gift_host_request_frame(void) {
    __atomic_add_fetch(&frames_requested, 1, __ATOMIC_RELAXED);
}

void gift_host_set_explicit_rendering(int32_t e) {
    LOG("explicit rendering: %d (thread %ld)", e, tid());
    __atomic_store_n(&explicit_rendering, e, __ATOMIC_RELAXED);
}

void gift_host_start_text_input(const char *text, int32_t text_len, int32_t sel_start, int32_t sel_end, int32_t cx,
                                int32_t cy, int32_t cw, int32_t ch, int32_t generation) {
    if (!text || text_len < 0) text_len = 0;
    LOG("keyboard shown: text=\"%.*s\" (%d bytes) selection=%d..%d caret=(%d,%d %dx%d) generation=%d (thread %ld)",
        text_len, text ? text : "", text_len, sel_start, sel_end, cx, cy, cw, ch, generation, tid());
    pthread_mutex_lock(&ime_mu);
    free(ime_text);
    ime_text = malloc((size_t)text_len + 1);
    if (text_len) memcpy(ime_text, text, (size_t)text_len);
    ime_text[text_len] = 0;
    ime_text_len = text_len;
    ime_generation = generation;
    ime_active = 1;
    pthread_mutex_unlock(&ime_mu);
}

void gift_host_dismiss_text_input(void) {
    LOG("keyboard hidden (thread %ld)", tid());
    pthread_mutex_lock(&ime_mu);
    ime_active = 0;
    pthread_mutex_unlock(&ime_mu);
}

/* ---- GL ------------------------------------------------------------------ */

static EGLDisplay dpy = EGL_NO_DISPLAY;
static EGLConfig config;
static EGLContext ctx = EGL_NO_CONTEXT;
static EGLSurface surf = EGL_NO_SURFACE;
static GLuint fbo, color_rb, depth_rb, junk_fbo, junk_buffer;
static unsigned char *pixels;
static int render_failed;

static int init_egl(void) {
    PFNEGLGETPLATFORMDISPLAYEXTPROC get_platform_display =
        (PFNEGLGETPLATFORMDISPLAYEXTPROC)eglGetProcAddress("eglGetPlatformDisplayEXT");
    if (get_platform_display)
        dpy = get_platform_display(EGL_PLATFORM_SURFACELESS_MESA, EGL_DEFAULT_DISPLAY, NULL);
    if (dpy == EGL_NO_DISPLAY) dpy = eglGetDisplay(EGL_DEFAULT_DISPLAY);
    EGLint major, minor;
    if (dpy == EGL_NO_DISPLAY || !eglInitialize(dpy, &major, &minor)) {
        LOG("eglInitialize failed: 0x%x", eglGetError());
        return -1;
    }
    LOG("EGL %d.%d, vendor %s", major, minor, eglQueryString(dpy, EGL_VENDOR));
    eglBindAPI(EGL_OPENGL_ES_API);

    EGLint attrs[] = {EGL_SURFACE_TYPE, EGL_PBUFFER_BIT, EGL_RENDERABLE_TYPE, EGL_OPENGL_ES3_BIT,
                      EGL_RED_SIZE, 8, EGL_GREEN_SIZE, 8, EGL_BLUE_SIZE, 8, EGL_ALPHA_SIZE, 8, EGL_NONE};
    EGLConfig conf;
    EGLint n = 0;
    int pbuffer = eglChooseConfig(dpy, attrs, &conf, 1, &n) && n > 0;
    if (!pbuffer) {
        attrs[1] = 0; /* any surface type: surfaceless */
        if (!eglChooseConfig(dpy, attrs, &conf, 1, &n) || n == 0) {
            LOG("eglChooseConfig failed: 0x%x", eglGetError());
            return -1;
        }
    }
    config = conf;
    EGLint ctx_attrs[] = {EGL_CONTEXT_MAJOR_VERSION, 3, EGL_CONTEXT_MINOR_VERSION, 0, EGL_NONE};
    ctx = eglCreateContext(dpy, conf, EGL_NO_CONTEXT, ctx_attrs);
    if (ctx == EGL_NO_CONTEXT) {
        LOG("eglCreateContext failed: 0x%x", eglGetError());
        return -1;
    }
    if (pbuffer) {
        EGLint pb_attrs[] = {EGL_WIDTH, 16, EGL_HEIGHT, 16, EGL_NONE};
        surf = eglCreatePbufferSurface(dpy, conf, pb_attrs);
    }
    LOG("surface: %s", surf != EGL_NO_SURFACE ? "pbuffer 16x16 (rendering goes to an FBO)" : "none (surfaceless)");
    return 0;
}

static int make_current(void) {
    if (!eglMakeCurrent(dpy, surf, surf, ctx)) {
        LOG("eglMakeCurrent failed: 0x%x", eglGetError());
        return -1;
    }
    LOG("GL_VERSION %s, GL_RENDERER %s (thread %ld)", glGetString(GL_VERSION), glGetString(GL_RENDERER), tid());
    return 0;
}

/* The target is an FBO with depth and stencil, as Qt Quick's are. A junk FBO
 * is created first so that the target's name is not 1: the program must pick
 * up whatever is bound, not assume a name. */
static int init_fbo(void) {
    glGenFramebuffers(1, &junk_fbo);
    glGenFramebuffers(1, &fbo);
    glGenRenderbuffers(1, &color_rb);
    glGenRenderbuffers(1, &depth_rb);
    glBindRenderbuffer(GL_RENDERBUFFER, color_rb);
    glRenderbufferStorage(GL_RENDERBUFFER, GL_RGBA8, cfg.fb_width, cfg.fb_height);
    glBindRenderbuffer(GL_RENDERBUFFER, depth_rb);
    glRenderbufferStorage(GL_RENDERBUFFER, GL_DEPTH24_STENCIL8, cfg.fb_width, cfg.fb_height);
    glBindFramebuffer(GL_FRAMEBUFFER, fbo);
    glFramebufferRenderbuffer(GL_FRAMEBUFFER, GL_COLOR_ATTACHMENT0, GL_RENDERBUFFER, color_rb);
    glFramebufferRenderbuffer(GL_FRAMEBUFFER, GL_DEPTH_STENCIL_ATTACHMENT, GL_RENDERBUFFER, depth_rb);
    GLenum st = glCheckFramebufferStatus(GL_FRAMEBUFFER);
    if (st != GL_FRAMEBUFFER_COMPLETE) {
        LOG("FBO incomplete: 0x%x", st);
        return -1;
    }
    glGenBuffers(1, &junk_buffer);
    pixels = malloc((size_t)cfg.fb_width * cfg.fb_height * 4);
    LOG("target FBO %u, %dx%d px", fbo, cfg.fb_width, cfg.fb_height);
    return 0;
}

static void write_png(int frame) {
    char path[4096];
    snprintf(path, sizeof path, "%s/frame_%04d.png", cfg.out, frame);
    FILE *f = fopen(path, "wb");
    if (!f) { LOG("cannot write %s: %s", path, strerror(errno)); return; }
    png_structp png = png_create_write_struct(PNG_LIBPNG_VER_STRING, NULL, NULL, NULL);
    png_infop info = png_create_info_struct(png);
    if (setjmp(png_jmpbuf(png))) { LOG("libpng failed on %s", path); fclose(f); return; }
    png_init_io(png, f);
    png_set_compression_level(png, 3);
    png_set_IHDR(png, info, cfg.fb_width, cfg.fb_height, 8, PNG_COLOR_TYPE_RGB_ALPHA, PNG_INTERLACE_NONE,
                 PNG_COMPRESSION_TYPE_DEFAULT, PNG_FILTER_TYPE_DEFAULT);
    png_write_info(png, info);
    /* GL's rows go bottom up. */
    for (int y = cfg.fb_height - 1; y >= 0; y--)
        png_write_row(png, pixels + (size_t)y * cfg.fb_width * 4);
    png_write_end(png, NULL);
    png_destroy_write_struct(&png, &info);
    fclose(f);
    LOG("wrote %s", path);
}

/* Set by newctx@F on the main thread, taken by the GL thread before the next
 * frame. */
static int context_loss_pending;

/* The context is lost: a new one, a new FBO, and init_gl again, as a host
 * that could not keep its context would do. Returns init_gl's result. */
static int replace_context(void) {
    LOG("context lost: making a new one");
    eglMakeCurrent(dpy, EGL_NO_SURFACE, EGL_NO_SURFACE, EGL_NO_CONTEXT);
    eglDestroyContext(dpy, ctx);
    EGLint ctx_attrs[] = {EGL_CONTEXT_MAJOR_VERSION, 3, EGL_CONTEXT_MINOR_VERSION, 0, EGL_NONE};
    ctx = eglCreateContext(dpy, config, EGL_NO_CONTEXT, ctx_attrs);
    if (ctx == EGL_NO_CONTEXT || make_current() != 0) return -1;
    free(pixels);
    if (init_fbo() != 0) return -1;
    const int32_t r = cb->init_gl();
    LOG("init_gl on the new context returned %d", r);
    return r;
}

/* What render returned, once it was not GIFT_RENDER_OK. */
static int render_result;

/* One frame, on the GL thread, the way a Qt host would do it. */
static void render_frame(int frame) {
    if (__atomic_exchange_n(&context_loss_pending, 0, __ATOMIC_ACQ_REL) && !render_failed &&
        replace_context() != 0) {
        LOG("the program cannot go on with the new context; quitting with status 1");
        render_result = GIFT_RENDER_FAILED;
        render_failed = 1;
    }

    /* The host uses the context too: another FBO, a buffer and a program of
     * its own, and it leaves them bound. */
    glBindFramebuffer(GL_FRAMEBUFFER, junk_fbo);
    glBindBuffer(GL_ARRAY_BUFFER, junk_buffer);
    glBindTexture(GL_TEXTURE_2D, 0);
    glDisable(GL_BLEND);
    glDisable(GL_SCISSOR_TEST);

    /* The target, cleared to a colour the program must paint over. */
    glBindFramebuffer(GL_FRAMEBUFFER, fbo);
    glViewport(0, 0, cfg.fb_width, cfg.fb_height);
    glClearColor(1.0f, 0.0f, 1.0f, 1.0f);
    glClear(GL_COLOR_BUFFER_BIT | GL_DEPTH_BUFFER_BIT | GL_STENCIL_BUFFER_BIT);

    if (!render_failed) {
        const int32_t r = cb->render(cfg.fb_width, cfg.fb_height);
        if (r == GIFT_RENDER_ENDED) {
            LOG("the program ended at frame %d", frame);
            render_result = r;
            render_failed = 1;
        } else if (r != GIFT_RENDER_OK) {
            LOG("render returned an error at frame %d", frame);
            render_result = GIFT_RENDER_FAILED;
            render_failed = 1;
        }
    }

    if (should_save(frame)) {
        glBindFramebuffer(GL_FRAMEBUFFER, fbo);
        glPixelStorei(GL_PACK_ALIGNMENT, 1);
        glReadPixels(0, 0, cfg.fb_width, cfg.fb_height, GL_RGBA, GL_UNSIGNED_BYTE, pixels);
        GLenum err = glGetError();
        if (err != GL_NO_ERROR) LOG("glReadPixels: 0x%x", err);
        write_png(frame);
    } else {
        glFinish();
    }
}

/* ---- the render thread ---------------------------------------------------- */

static pthread_mutex_t mu = PTHREAD_MUTEX_INITIALIZER;
static pthread_cond_t cv = PTHREAD_COND_INITIALIZER;
static int requested = -1;   /* frame the main thread asks for */
static int rendered = -1;    /* last frame the render thread finished */
static int gl_ready = 0;     /* 1 ok, -1 failed */
static int quit = 0;

static int gl_setup(void) {
    if (make_current() != 0 || init_fbo() != 0) return -1;
    if (cb->init_gl() != 0) {
        LOG("init_gl failed");
        return -1;
    }
    return 0;
}

static void *render_thread(void *arg) {
    (void)arg;
    int ok = gl_setup();
    pthread_mutex_lock(&mu);
    gl_ready = ok == 0 ? 1 : -1;
    pthread_cond_broadcast(&cv);
    while (ok == 0) {
        while (requested == rendered && !quit) pthread_cond_wait(&cv, &mu);
        if (quit) break;
        int f = requested;
        pthread_mutex_unlock(&mu);
        render_frame(f);
        pthread_mutex_lock(&mu);
        rendered = f;
        pthread_cond_broadcast(&cv);
    }
    pthread_mutex_unlock(&mu);
    eglMakeCurrent(dpy, EGL_NO_SURFACE, EGL_NO_SURFACE, EGL_NO_CONTEXT);
    return NULL;
}

/* ---- events from the main thread ----------------------------------------- */

static int utf16_len(const char *s) {
    int n = 0;
    for (const unsigned char *p = (const unsigned char *)s; *p; p++) {
        if ((*p & 0xC0) == 0x80) continue;
        n += (*p >= 0xF0) ? 2 : 1;
    }
    return n;
}

static void deliver_events(int frame) {
    for (int i = 0; i < cfg.event_count; i++) {
        event *e = &cfg.events[i];
        if (e->frame != frame) continue;
        switch (e->kind) {
        case EV_TAP_DOWN:
            LOG("frame %d: touch down at (%.0f, %.0f)", frame, e->x, e->y);
            cb->touch(1, GIFT_TOUCH_BEGAN, e->x, e->y);
            break;
        case EV_TAP_UP:
            LOG("frame %d: touch up at (%.0f, %.0f)", frame, e->x, e->y);
            cb->touch(1, GIFT_TOUCH_ENDED, e->x, e->y);
            break;
        case EV_COMPOSE:
        case EV_COMMIT: {
            pthread_mutex_lock(&ime_mu);
            int active = ime_active, gen = ime_generation;
            /* A test seed holds no NUL; the length is checked anyway. */
            char *seed = strdup(ime_text ? ime_text : "");
            if (ime_text && (int)strlen(seed) != ime_text_len) LOG("frame %d: the seed holds a NUL", frame);
            pthread_mutex_unlock(&ime_mu);
            if (!active) {
                LOG("frame %d: no text input session, '%s' dropped", frame, e->text);
                free(seed);
                break;
            }
            /* The input method appends to what the field was seeded with. */
            size_t n = strlen(seed) + strlen(e->text) + 1;
            char *buf = malloc(n);
            snprintf(buf, n, "%s%s", seed, e->text);
            int start = utf16_len(seed), end = utf16_len(buf);
            if (e->kind == EV_COMPOSE) {
                LOG("frame %d: composing \"%s\" (generation %d)", frame, buf, gen);
                cb->text_input_state(buf, (int32_t)strlen(buf), end, end, start, end, gen);
            } else {
                LOG("frame %d: committing \"%s\" (generation %d)", frame, buf, gen);
                cb->text_input_state(buf, (int32_t)strlen(buf), end, end, -1, -1, gen);
            }
            free(buf);
            free(seed);
            break;
        }
        case EV_HIDEKB:
            LOG("frame %d: user hides the keyboard", frame);
            gift_host_dismiss_text_input();
            cb->text_input_ended();
            break;
        case EV_KEY_DOWN:
        case EV_KEY_UP:
            LOG("frame %d: key %d %s", frame, (int)e->x, e->kind == EV_KEY_DOWN ? "down" : "up");
            cb->key((int32_t)e->x, e->kind == EV_KEY_DOWN);
            break;
        case EV_NEWCTX:
            LOG("frame %d: the GL context will be lost", frame);
            __atomic_store_n(&context_loss_pending, 1, __ATOMIC_RELEASE);
            break;
        case EV_ACTIVE:
            LOG("frame %d: active", frame);
            cb->lifecycle(1);
            break;
        case EV_INACTIVE:
            LOG("frame %d: inactive", frame);
            cb->lifecycle(0);
            break;
        }
    }
}

static void sleep_ms(int ms) {
    struct timespec ts = {ms / 1000, (long)(ms % 1000) * 1000000L};
    nanosleep(&ts, NULL);
}

/* ---- entry ---------------------------------------------------------------- */

int32_t gift_host_run(int32_t argc, char **argv, const gift_host_callbacks *callbacks) {
    cb = callbacks;
    if (!cb || cb->abi_version != GIFT_HOST_ABI_VERSION || cb->size < sizeof(gift_host_callbacks)) {
        LOG("ABI mismatch: program %u/%u bytes, host %u/%zu bytes", cb ? cb->abi_version : 0,
            cb ? cb->size : 0, GIFT_HOST_ABI_VERSION, sizeof(gift_host_callbacks));
        return 70;
    }
    configure();
    LOG("gift_host_run on thread %ld (pid %d), argv[0]=%s argc=%d", tid(), getpid(), argc > 0 ? argv[0] : "?", argc);
    LOG("view %.0fx%.0f logical px at scale %.2f -> %dx%d px, %d frames, %s", cfg.width, cfg.height, cfg.scale,
        cfg.fb_width, cfg.fb_height, cfg.frames, cfg.threaded ? "render thread" : "main thread renders");
    mkdir(cfg.out, 0755);

    if (init_egl() != 0) return 1;

    cb->layout(cfg.width, cfg.height, cfg.scale);
    cb->safe_area(0, 0, 0, 0);
    cb->lifecycle(1);

    pthread_t th;
    if (cfg.threaded) {
        pthread_create(&th, NULL, render_thread, NULL);
        pthread_mutex_lock(&mu);
        while (gl_ready == 0) pthread_cond_wait(&cv, &mu);
        pthread_mutex_unlock(&mu);
        if (gl_ready < 0) {
            pthread_join(th, NULL);
            return 1;
        }
    } else if (gl_setup() != 0) {
        return 1;
    }

    struct timespec t0, t1;
    clock_gettime(CLOCK_MONOTONIC, &t0);
    int f = 0;
    for (; f < cfg.frames && !render_failed; f++) {
        deliver_events(f);
        if (cfg.threaded) {
            pthread_mutex_lock(&mu);
            requested = f;
            pthread_cond_broadcast(&cv);
            while (rendered != f) pthread_cond_wait(&cv, &mu);
            pthread_mutex_unlock(&mu);
        } else {
            render_frame(f);
        }
        sleep_ms(cfg.interval_ms);
    }
    clock_gettime(CLOCK_MONOTONIC, &t1);

    if (cfg.threaded) {
        pthread_mutex_lock(&mu);
        quit = 1;
        pthread_cond_broadcast(&cv);
        pthread_mutex_unlock(&mu);
        pthread_join(th, NULL);
    }
    double secs = (t1.tv_sec - t0.tv_sec) + (t1.tv_nsec - t0.tv_nsec) / 1e9;
    if (render_result == GIFT_RENDER_ENDED) {
        LOG("the program ended after %.2f s", secs);
        return 0;
    }
    LOG("done: %d frames in %.2f s, %d frame requests, explicit rendering %d", f, secs,
        frames_requested, explicit_rendering);
    return render_failed ? 1 : 0;
}
