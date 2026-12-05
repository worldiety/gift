# Builds the headless gift host. Run inside the Sailfish OS build environment
# (sfos-build:5.1.0.11-aarch64), which has Mesa's EGL/GLES and libpng.
#
#   make           libgifthost.so: the host as a library (layout A, the Go
#                  executable loads it)
#   make launcher  gift-headless: the host as an executable that loads the
#                  program's libgiftapp.so (layout C)

CC ?= gcc
CFLAGS ?= -O2 -g -Wall -Wextra
OUT ?= libgifthost.so
LAUNCHER ?= gift-headless

$(OUT): headless.c ../gift_host.h
	$(CC) $(CFLAGS) -fPIC -shared -Wl,-soname,libgifthost.so -o $@ headless.c -lEGL -lGLESv2 -lpng -lpthread

launcher: $(LAUNCHER)

$(LAUNCHER): launcher.c headless.c ../gift_host.h ../gift_app_loader.h
	$(CC) $(CFLAGS) -o $@ launcher.c headless.c -lEGL -lGLESv2 -lpng -lpthread -ldl

clean:
	rm -f $(OUT) $(LAUNCHER)

.PHONY: clean launcher
