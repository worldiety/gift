#!/usr/bin/env bash
# build-headless-test.sh - builds cmd/example-sailfish for Sailfish OS
# (linux/arm64, no cgo) against the patched Ebitengine, builds the headless
# host (sailfish/shim/headless) in the Sailfish OS build environment, runs the
# example in that environment on Mesa's llvmpipe and copies the frames out.
#
#   sailfish/scripts/build-headless-test.sh [output directory]
#
# The output (default: sailfish/out, ignored by git) receives example-sailfish,
# libgifthost.so, run.log and frames/frame_NNNN.png.
#
# Needs: go, git, docker with the image sfos-build:5.1.0.11-aarch64 (made by
# make-image.sh on first use). The only other thing fetched is Mesa's
# software DRI driver from the official Jolla repositories, into a local image
# derived from that one.
#
# Environment:
#   SFOS_IMAGE        build image (default sfos-build:5.1.0.11-aarch64)
#   GIFT_HEADLESS_*   passed to the headless host; see headless.c. The default
#                     script taps the button twice, types into the field and
#                     presses the keyboard's Enter.
set -euo pipefail

repo=$(cd "$(dirname "$0")/../.." && pwd)
out=$(mkdir -p "${1:-$repo/sailfish/out}" && cd "${1:-$repo/sailfish/out}" && pwd)
image=${SFOS_IMAGE:-sfos-build:5.1.0.11-aarch64}
gl_image="${image%%:*}-gl:${image#*:}"
platform=linux/arm64

echo "== build image $image"
SFOS_IMAGE=$image "$repo/sailfish/scripts/make-image.sh"

echo "== patched Ebitengine"
ebiten=$("$repo/sailfish/scripts/prepare-ebiten.sh" | tail -n1)

echo "== example-sailfish (linux/arm64, CGO_ENABLED=0, -tags sailfish)"
# A go.work of its own replaces Ebitengine without touching go.mod or go.sum.
work=$(mktemp -d)
trap 'rm -rf "$work"' EXIT
cat >"$work/go.work" <<EOF
go $(cd "$repo" && GOPROXY=off go list -m -f '{{.GoVersion}}')

use "$repo"

replace github.com/hajimehoshi/ebiten/v2 => "$ebiten"
EOF
(cd "$repo" && GOWORK="$work/go.work" GOPROXY=off GOFLAGS=-mod=readonly CGO_ENABLED=0 GOOS=linux GOARCH=arm64 \
	go build -tags sailfish -trimpath -o "$out/example-sailfish" ./cmd/example-sailfish)

echo "== build image with Mesa's software rasteriser ($gl_image)"
if ! docker image inspect "$gl_image" >/dev/null 2>&1; then
	printf 'FROM %s\nRUN zypper --non-interactive in mesa-llvmpipe-dri-swrast-driver && zypper clean -a\n' "$image" |
		docker build --platform "$platform" -t "$gl_image" -
fi

echo "== headless host (gcc in $gl_image)"
docker run --rm --platform "$platform" \
	-v "$repo/sailfish/shim:/src:ro" -v "$out:/out" \
	"$gl_image" make -B -C /src/headless OUT=/out/libgifthost.so

echo "== run"
# The view is an Xperia 10's: 1080x2520 physical pixels would be exact; a
# 540x1080 logical view at scale 2 keeps the frames small and the arithmetic
# obvious. Taps are in logical pixels: the button is at (270, 414), the text
# field at (270, 506).
script=${GIFT_HEADLESS_SCRIPT:-"tap@20:270,414;tap@40:270,414;tap@60:270,506;text@75:Sailfish;key@85:enter"}
rm -rf "$out/frames"
# The run may fail (a crash, no EGL): its status is kept, and the
# dependencies and frames below are listed all the same.
set +e
docker run --rm --platform "$platform" -v "$out:/app" -w /app \
	-e EGL_PLATFORM=surfaceless \
	-e GIFT_HEADLESS_OUT=/app/frames \
	-e GIFT_HEADLESS_SIZE="${GIFT_HEADLESS_SIZE:-540x1080}" \
	-e GIFT_HEADLESS_SCALE="${GIFT_HEADLESS_SCALE:-2}" \
	-e GIFT_HEADLESS_FRAMES="${GIFT_HEADLESS_FRAMES:-100}" \
	-e GIFT_HEADLESS_SAVE="${GIFT_HEADLESS_SAVE:-0,19,35,55,99}" \
	-e GIFT_HEADLESS_THREADED="${GIFT_HEADLESS_THREADED:-1}" \
	-e GIFT_HEADLESS_SCRIPT="$script" \
	"$gl_image" ./example-sailfish 2>&1 | tee "$out/run.log"
status=${PIPESTATUS[0]}
set -e

echo "== runtime dependencies of example-sailfish"
docker run --rm --platform "$platform" -v "$out:/app" "$gl_image" bash -c \
	'readelf -lW /app/example-sailfish | grep -i interpreter; readelf -dW /app/example-sailfish | grep NEEDED;
	 echo "glibc: $(ldd --version | head -n1)"; ldd /app/example-sailfish' | tee "$out/deps.txt"

echo "== frames in $out/frames"
ls -1 "$out/frames" 2>/dev/null || echo "(none)"
if [[ "$status" -ne 0 ]]; then
	echo "== the run failed with status $status; see $out/run.log" >&2
fi
exit "$status"
