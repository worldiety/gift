#!/usr/bin/env bash
# smoke-rpm.sh - tests the package build-rpm.sh made, as far as a container
# without a display allows:
#
#   1. render: the package's libgiftapp.so, loaded by the headless launcher
#      (sailfish/shim/headless, layout C) on Mesa's llvmpipe, renders 100
#      frames, with taps, an input method commit and the keyboard's Enter;
#      frames go to <out>/smoke/frames. Then a lost GL context: the program
#      must refuse the new one with a clear message, and the host quit with
#      status 1 (gift_host.h, "GL context").
#   2. start: the package is installed in the build environment and its
#      launcher started on Qt's "offscreen" platform: the Go library loads,
#      Silica's ApplicationWindow and the GiftView come up and report their
#      layout to the program. There is no OpenGL on that platform (and Mesa
#      cannot make window surfaces without a display server), so the scene
#      graph stops there, and Silica crashes on the way out (SIGSEGV in
#      libsailfishsilicaplugin.so, as it does for a plain Silica window
#      there); the test checks the log, not the exit status: the layout, and
#      that the window keeps its GL context and scene graph.
#
#   sailfish/scripts/smoke-rpm.sh [rpm output directory]
#
# Images: sfos-build-gl (see build-headless-test.sh) and sfos-smoke, both
# derived from sfos-build:5.1.0.11-aarch64 with packages from the official
# Jolla repositories (Mesa's software DRI driver; Qt's offscreen and
# minimalegl platform plugins), built on first use.
set -euo pipefail

repo=$(cd "$(dirname "$0")/../.." && pwd)
out=$(cd "${1:-$repo/sailfish/out/rpm}" && pwd)
image=${SFOS_IMAGE:-sfos-build:5.1.0.11-aarch64}
gl_image="${image%%:*}-gl:${image#*:}"
smoke_image="${image%%-build:*}-smoke:${image#*:}"
platform=linux/arm64
rpm=$(ls -t "$out"/harbour-giftdemo-*.aarch64.rpm | head -n1)
smoke="$out/smoke"
rm -rf "$smoke"
mkdir -p "$smoke/frames"

SFOS_IMAGE=$image "$repo/sailfish/scripts/make-image.sh"

if ! docker image inspect "$gl_image" >/dev/null 2>&1; then
	printf 'FROM %s\nRUN zypper --non-interactive in mesa-llvmpipe-dri-swrast-driver && zypper clean -a\n' "$image" |
		docker build --platform "$platform" -t "$gl_image" -
fi
if ! docker image inspect "$smoke_image" >/dev/null 2>&1; then
	printf 'FROM %s\nRUN zypper --non-interactive in qt5-plugin-platform-offscreen qt5-plugin-platform-minimalegl && zypper clean -a\n' "$gl_image" |
		docker build --platform "$platform" -t "$smoke_image" -
fi

echo "== 1. render: libgiftapp.so in the headless launcher (layout C)"
cp "$out/stage/lib/libgiftapp.so" "$smoke/"
docker run --rm --platform "$platform" -v "$repo/sailfish/shim:/src:ro" -v "$smoke:/app" -w /app \
	-e EGL_PLATFORM=surfaceless -e GIFT_HEADLESS_OUT=/app/frames -e GIFT_HEADLESS_FRAMES=100 \
	-e GIFT_HEADLESS_SAVE=0,35,99 \
	-e "GIFT_HEADLESS_SCRIPT=tap@20:270,414;tap@40:270,414;tap@60:270,506;text@75:Sailfish;key@85:enter" \
	"$gl_image" bash -c 'make -s -B -C /src/headless launcher LAUNCHER=/tmp/gift-headless &&
		GIFT_APP_LIBRARY=/app/libgiftapp.so /tmp/gift-headless' 2>&1 | tee "$smoke/render.log" | tail -n3
grep -q "done: 100 frames" "$smoke/render.log"

echo "== 1b. a lost GL context ends the program, saying why"
set +e
docker run --rm --platform "$platform" -v "$repo/sailfish/shim:/src:ro" -v "$smoke:/app" -w /app \
	-e EGL_PLATFORM=surfaceless -e GIFT_HEADLESS_OUT=/tmp/frames -e GIFT_HEADLESS_FRAMES=40 \
	-e GIFT_HEADLESS_SAVE=0 -e "GIFT_HEADLESS_SCRIPT=newctx@20" \
	"$gl_image" bash -c 'make -s -B -C /src/headless launcher LAUNCHER=/tmp/gift-headless &&
		GIFT_APP_LIBRARY=/app/libgiftapp.so /tmp/gift-headless' >"$smoke/contextloss.log" 2>&1
status=$?
set -e
grep -E "context|init_gl" "$smoke/contextloss.log" | tail -n4
if [[ $status -ne 1 ]] || ! grep -q "GL context was replaced" "$smoke/contextloss.log"; then
	echo "smoke-rpm: a lost GL context did not end the program clearly (status $status)" >&2
	exit 1
fi

echo "== 2. start: the installed package on Qt's offscreen platform"
docker run --rm --platform "$platform" -v "$out:/out:ro" -v "$smoke:/smoke" "$smoke_image" bash -c '
	rpm -i --quiet /out/'"$(basename "$rpm")"'
	QT_LOGGING_TO_CONSOLE=1 QT_QPA_PLATFORM=offscreen XDG_RUNTIME_DIR=/tmp timeout 60 /usr/bin/harbour-giftdemo
	echo "exit status $?"' >"$smoke/start.log" 2>&1 || true
grep -E "^gift.host|exit status" "$smoke/start.log"
grep -q "gift.host: layout:" "$smoke/start.log"
grep -q "gift.host: persistent GL context true and scene graph true" "$smoke/start.log"

echo "== passed; frames and logs in $smoke"
