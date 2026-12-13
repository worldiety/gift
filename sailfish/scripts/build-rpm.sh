#!/usr/bin/env bash
# build-rpm.sh - builds harbour-giftdemo, an installable Sailfish OS package
# (aarch64) of cmd/example-sailfish, and checks it with Jolla's Harbour RPM
# validator.
#
#   sailfish/scripts/build-rpm.sh [output directory]
#
# The package uses layout C of sailfish/shim/gift_host.h:
#   /usr/bin/harbour-giftdemo                       the Qt / Silica launcher
#                                                   (sailfish/shim/qt, C++)
#   /usr/share/harbour-giftdemo/lib/libgiftapp.so   the gift program, Go,
#                                                   -buildmode=c-shared
#   /usr/share/harbour-giftdemo/qml/                the launcher's QML
#
# Steps: the Go library is built here with the host's go, with cgo, whose C
# compiler and linker are the build environment's gcc (sfos-gcc.sh); the
# launcher is built, the host's unit test run and the RPM made with rpmbuild
# in the Sailfish OS build environment; then the RPM is listed (files,
# requires, provides), the dependencies resolved, and the Harbour validator
# (sdk-harbour-rpmvalidator) run on it.
#
# cgo compiles runtime/cgo from GOROOT inside the container, so GOROOT must be
# under a path Docker shares; a GOROOT elsewhere (Homebrew's /opt/homebrew is
# not shared by default) is copied once to ~/sfos-eval/go-<version>.
#
# Every build gets a release of its own, its UTC time (digits only, as
# Harbour wants a release), so that a rebuilt package replaces the installed
# one (pkcon and rpm -U refuse the same version-release). The launcher logs
# the build id <version>-<release>+g<commit> and the info page shows it.
#
# Output (default: sailfish/out/rpm, ignored by git):
#   harbour-giftdemo-<version>-<release>.aarch64.rpm
#   files.txt requires.txt provides.txt ldd.txt validator.txt
#   stage/ (what went into the package)
#
# Needs: go, git, python3, docker with the image sfos-build:5.1.0.11-aarch64,
# which make-image.sh makes on first use (that downloads the Sailfish SDK
# target; see there). Otherwise nothing is downloaded: Go modules come from
# the module cache (GOPROXY=off).
#
# Environment:
#   SFOS_IMAGE    build image (default sfos-build:5.1.0.11-aarch64)
#   SFOS_GOROOT   a GOROOT Docker can share, used as it is (default: go env
#                 GOROOT if it is under /Users, else a copy of it in
#                 ~/sfos-eval/go-<version>)
#   GIFT_RELEASE  the package's release (default the UTC time, YYYYMMDDhhmmss;
#                 Harbour allows digits, '.' and '_' only)
set -euo pipefail

repo=$(cd "$(dirname "$0")/../.." && pwd)
out=$(mkdir -p "${1:-$repo/sailfish/out/rpm}" && cd "${1:-$repo/sailfish/out/rpm}" && pwd)
image=${SFOS_IMAGE:-sfos-build:5.1.0.11-aarch64}
export SFOS_IMAGE=$image
platform=linux/arm64
name=harbour-giftdemo
stage="$out/stage"
version=$(sed -n 's/^Version:[[:space:]]*//p' "$repo/sailfish/rpm/$name.spec")
release=${GIFT_RELEASE:-$(date -u +%Y%m%d%H%M%S)}
build_id="$version-$release+g$(git -C "$repo" rev-parse --short HEAD 2>/dev/null || echo unknown)"

rm -rf "$stage"
rm -f "$out"/*.rpm
mkdir -p "$stage/lib"

echo "== build image $image"
"$repo/sailfish/scripts/make-image.sh"

echo "== patched Ebitengine"
ebiten=$("$repo/sailfish/scripts/prepare-ebiten.sh" | tail -n1)

# A usable GOROOT has the go command and runtime/cgo's sources.
goroot_ok() { [[ -x "$1/bin/go" && -d "$1/src/runtime/cgo" ]]; }
if [[ -n "${SFOS_GOROOT:-}" ]]; then
	goroot=$SFOS_GOROOT
	if ! goroot_ok "$goroot"; then
		echo "build-rpm: SFOS_GOROOT=$goroot is no GOROOT (bin/go, src/runtime/cgo)" >&2
		exit 1
	fi
else
	goroot=$(go env GOROOT)
	if [[ "$goroot" != /Users/* ]]; then
		goroot="$HOME/sfos-eval/go-$(go env GOVERSION)"
		if ! goroot_ok "$goroot"; then
			echo "== copying GOROOT to $goroot (once; Docker must see runtime/cgo)"
			# Into a temporary directory first: an interrupted copy must not be
			# taken for a GOROOT next time.
			rm -rf "$goroot" "$goroot.part"
			mkdir -p "$(dirname "$goroot")"
			cp -R "$(go env GOROOT)" "$goroot.part"
			mv "$goroot.part" "$goroot"
		fi
	fi
fi

echo "== libgiftapp.so: the Go program (linux/arm64, cgo, -buildmode=c-shared, -tags sailfish)"
# A go.work of its own replaces Ebitengine without touching go.mod or go.sum.
# It lives in the output directory, which Docker shares, as do the temporary
# files of the go command (cgo hands them to the container's gcc).
work="$out/.work"
rm -rf "$work"
mkdir -p "$work/tmp"
trap 'rm -rf "$work"' EXIT
cat >"$work/go.work" <<EOF
go $(cd "$repo" && GOPROXY=off go list -m -f '{{.GoVersion}}')

use "$repo"

replace github.com/hajimehoshi/ebiten/v2 => "$ebiten"
EOF
# netgo, osusergo: no cgo in net and os/user. -s -w: Harbour wants stripped
# binaries.
(cd "$repo" && SFOS_GCC_MOUNTS="$repo:$goroot:$(go env GOMODCACHE):$ebiten:$work" \
	TMPDIR="$work/tmp" GOTMPDIR="$work/tmp" GOROOT="$goroot" \
	GOWORK="$work/go.work" GOPROXY=off GOFLAGS=-mod=readonly CGO_ENABLED=1 GOOS=linux GOARCH=arm64 \
	CC="'$repo/sailfish/scripts/sfos-gcc.sh'" \
	"$goroot/bin/go" build -tags 'sailfish netgo osusergo' -trimpath -buildmode=c-shared -ldflags='-s -w' \
	-o "$stage/lib/libgiftapp.so" ./cmd/example-sailfish)
rm -f "$stage/lib/libgiftapp.h" # cgo's header of the exports; gift_host.h is the contract

echo "== QML, desktop file, icons"
cp -R "$repo/sailfish/shim/qt/qml" "$stage/qml"
# The application's own copy of the host's QML, under the name libsailfishapp
# looks for (/usr/share/<app>/qml/<app>.qml); the launcher prefers it over the
# copy built in, and the validator checks its imports.
mv "$stage/qml/gift-host.qml" "$stage/qml/$name.qml"
cp "$repo/sailfish/rpm/$name.desktop" "$stage/"
python3 "$repo/sailfish/rpm/make-icons.py" "$stage/icons"

echo "== launcher, unit test, rpmbuild, checks (in $image), build $build_id"
docker run --rm --platform "$platform" \
	-v "$repo/sailfish:/src:ro" -v "$out:/out" \
	-e "GIFT_NAME=$name" -e "GIFT_RELEASE=$release" -e "GIFT_BUILD_ID=$build_id" \
	"$image" bash -euo pipefail -c '
	name=$GIFT_NAME

	echo "-- launcher /usr/bin/$name"
	mkdir -p /tmp/build && cd /tmp/build
	qmake /src/shim/qt/launcher.pro GIFT_APP_NAME=$name GIFT_BUILD_ID=$GIFT_BUILD_ID >/dev/null
	make -j"$(nproc)" >make.log 2>&1 || { cat make.log; exit 1; }
	grep -E "warning|error" make.log || true
	strip --strip-unneeded $name
	cp $name /out/stage/

	echo "-- ImeBuffer unit test"
	g++ -std=c++14 -fPIC -I/usr/include/qt5 -I/usr/include/qt5/QtCore \
		/src/shim/qt/tests/imebuffer_test.cpp /src/shim/qt/imebuffer.cpp -lQt5Core -o /tmp/imebuffer_test
	/tmp/imebuffer_test | tail -n1

	echo "-- rpmbuild"
	rpmbuild -bb --quiet --define "_topdir /tmp/rpmbuild" --define "giftstage /out/stage" \
		--define "giftrelease $GIFT_RELEASE" /src/rpm/$name.spec
	rpm=$(ls /tmp/rpmbuild/RPMS/aarch64/$name-*.rpm)
	cp "$rpm" /out/
	rpm=/out/$(basename "$rpm")

	rpm -qlp "$rpm" >/out/files.txt
	rpm -qpR "$rpm" >/out/requires.txt
	rpm -qp --provides "$rpm" >/out/provides.txt
	{
		for f in /out/stage/$name /out/stage/lib/libgiftapp.so; do
			echo "## $f"
			file "$f"
			readelf -dW "$f" | grep -E "NEEDED|RPATH|RUNPATH|SONAME|FLAGS"
			echo "# glibc versions referenced"
			objdump -T "$f" | grep -o "GLIBC_[0-9.]*" | sort -uV | tr "\n" " "; echo
			echo "# ldd (as installed: the launcher finds the library through its RPATH)"
			echo
		done
		mkdir -p /tmp/root/usr/bin /tmp/root/usr/share/$name/lib
		cp /out/stage/$name /tmp/root/usr/bin/
		cp /out/stage/lib/libgiftapp.so /tmp/root/usr/share/$name/lib/
		ldd /tmp/root/usr/bin/$name
		ldd /tmp/root/usr/share/$name/lib/libgiftapp.so
	} >/out/ldd.txt 2>&1

	echo "-- Harbour validator ($(cat /usr/share/sdk-harbour-rpmvalidator/version))"
	set +e
	/usr/libexec/sdk-harbour-rpmvalidator/rpmvalidation.sh "$rpm" 2>&1 |
		sed -e "s/\x1b\[[0-9;]*m//g" >/out/validator.txt
	set -e
	grep -E "^(ERROR|WARNING)|Validation (succeeded|failed)" /out/validator.txt || true
	'

echo "== $out"
ls -1 "$out"/*.rpm
