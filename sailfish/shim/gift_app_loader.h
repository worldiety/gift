/*
 * gift_app_loader.h - layout C's start (see gift_host.h): loads the program's
 * library, hands it the host's gift_host_* functions as a gift_host_api table
 * and receives its callbacks. Header only, C, shared by the Qt launcher and
 * the headless test launcher; both then call gift_host_run with the
 * callbacks.
 *
 * Where the library is looked for, first hit wins:
 *   1. $GIFT_APP_LIBRARY, a path;
 *   2. GIFT_APP_LIBRARY by name, which the dynamic loader finds through the
 *      executable's RPATH (a Harbour package: $ORIGIN/../share/<app>/lib);
 *   3. GIFT_APP_LIBRARY next to the executable (a test directory).
 *
 * Copyright the gift authors. BSD-2-Clause.
 */
#ifndef GIFT_APP_LOADER_H
#define GIFT_APP_LOADER_H

#include <dlfcn.h>
#include <limits.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

#include "gift_host.h"

/* Loads the program and fills cb. Returns 0, or nonzero after printing why
 * to stderr. Called on the main thread, once. */
static int gift_app_load(gift_host_callbacks *cb) {
    static const gift_host_api api = {
        GIFT_HOST_API_VERSION,
        sizeof(gift_host_api),
        gift_host_request_frame,
        gift_host_set_explicit_rendering,
        gift_host_start_text_input,
        gift_host_dismiss_text_input,
    };
    /* RTLD_LOCAL: the program's symbols (Go's runtime among them) stay out
     * of the global namespace the host's libraries resolve against. */
    const int flags = RTLD_NOW | RTLD_LOCAL;
    void *lib = NULL;
    const char *env = getenv("GIFT_APP_LIBRARY");
    if (env && *env) {
        lib = dlopen(env, flags);
        if (!lib) fprintf(stderr, "[gift] cannot load %s: %s\n", env, dlerror());
    } else {
        lib = dlopen(GIFT_APP_LIBRARY, flags);
        if (!lib) {
            const char *err = dlerror();
            char exe[PATH_MAX], path[PATH_MAX + 64];
            ssize_t n = readlink("/proc/self/exe", exe, sizeof exe - 1);
            if (n > 0) {
                exe[n] = 0;
                char *slash = strrchr(exe, '/');
                if (slash) *slash = 0;
                snprintf(path, sizeof path, "%s/%s", exe, GIFT_APP_LIBRARY);
                lib = dlopen(path, flags);
            }
            if (!lib) fprintf(stderr, "[gift] cannot load %s: %s\n", GIFT_APP_LIBRARY, err ? err : "not found");
        }
    }
    if (!lib) return 1;

    typedef int32_t (*init_fn)(const gift_host_api *, gift_host_callbacks *);
    init_fn init = (init_fn)dlsym(lib, "gift_app_init");
    if (!init) {
        fprintf(stderr, "[gift] the program's library lacks gift_app_init: %s\n", dlerror());
        return 1;
    }
    memset(cb, 0, sizeof *cb);
    if (init(&api, cb) != 0) {
        fprintf(stderr, "[gift] gift_app_init failed\n");
        return 1;
    }
    return 0;
}

#endif /* GIFT_APP_LOADER_H */
