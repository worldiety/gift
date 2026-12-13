#!/usr/bin/env bash
# make-image.sh - makes the Docker image the Sailfish OS build runs in,
# sfos-build:<version>-aarch64, unless it exists already. The other scripts
# call it first; with the image in place it does nothing.
#
#   sailfish/scripts/make-image.sh
#
# Steps (each skipped when its result exists):
#   1. download Jolla's Sailfish SDK build target for aarch64,
#        https://releases.sailfishos.org/sdk/targets/Sailfish_OS-<version>-Sailfish_SDK_Target-aarch64.tar.7z
#      into $SFOS_DL and check its MD5 sum (built in for 5.1.0.11, else the
#      .md5sum published next to the archive);
#   2. unpack it with 7-Zip (7zz or 7z on the host; without one, in a
#      throwaway alpine container that installs 7zip) and import the root file
#      system as sfos-target:<version>-aarch64;
#   3. install gcc, gcc-c++ and make from Jolla's repositories on top:
#      sfos-build:<version>-aarch64.
#
# The target is about 200 MB packed and 1 GB unpacked; the image is native
# arm64 (on an Intel machine Docker needs QEMU's binfmt handlers for it).
#
# Environment:
#   SFOS_IMAGE       the image to make (default sfos-build:5.1.0.11-aarch64);
#                    the tag names the Sailfish OS version
#   SFOS_DL          download directory (default ~/sfos-eval/dl)
#   SFOS_TARGET_TAR  an unpacked target archive (.tar) to import instead of
#                    downloading and unpacking one
set -euo pipefail

image=${SFOS_IMAGE:-sfos-build:5.1.0.11-aarch64}
if docker image inspect "$image" >/dev/null 2>&1; then
	exit 0
fi

platform=linux/arm64
tag=${image#*:}                 # 5.1.0.11-aarch64
version=${tag%-aarch64}         # 5.1.0.11
repo_name=${image%%:*}          # sfos-build
target_image="${repo_name%-build}-target:$tag"
name="Sailfish_OS-$version-Sailfish_SDK_Target-aarch64"
url="https://releases.sailfishos.org/sdk/targets/$name.tar.7z"
dl=${SFOS_DL:-$HOME/sfos-eval/dl}

case "$version" in
5.1.0.11) md5=24b40e5e6c1366996dc5a4a69a46e3b3 ;;
*) md5= ;;
esac

md5_of() {
	if command -v md5sum >/dev/null; then md5sum "$1" | cut -d' ' -f1; else md5 -q "$1"; fi
}

if ! docker image inspect "$target_image" >/dev/null 2>&1; then
	tar=${SFOS_TARGET_TAR:-}
	if [[ -z "$tar" ]]; then
		mkdir -p "$dl"
		archive="$dl/$name.tar.7z"
		if [[ ! -f "$archive" ]]; then
			echo "== downloading $url"
			curl -fL --retry 3 -o "$archive.part" "$url"
			mv "$archive.part" "$archive"
		fi
		if [[ -z "$md5" ]]; then
			curl -fsSL -o "$archive.md5sum" "$url.md5sum"
			md5=$(cut -d' ' -f1 <"$archive.md5sum")
		fi
		got=$(md5_of "$archive")
		if [[ "$got" != "$md5" ]]; then
			echo "make-image: $archive has MD5 $got, want $md5; remove it and run again" >&2
			exit 1
		fi
		echo "== MD5 $got ok"

		tar="$dl/$name.tar"
		if [[ ! -f "$tar" ]]; then
			echo "== unpacking $archive"
			if command -v 7zz >/dev/null; then
				7zz x -so "$archive" >"$tar.part"
			elif command -v 7z >/dev/null; then
				7z x -so "$archive" >"$tar.part"
			else
				docker run --rm -v "$dl:/dl" alpine:3.20 sh -c \
					"apk add --no-cache 7zip >/dev/null && 7z x -so '/dl/$name.tar.7z'" >"$tar.part"
			fi
			mv "$tar.part" "$tar"
		fi
	fi
	echo "== importing $tar as $target_image"
	docker import --platform "$platform" "$tar" "$target_image"
fi

echo "== $image: gcc, gcc-c++, make from Jolla's repositories"
printf 'FROM %s\nRUN zypper --non-interactive --gpg-auto-import-keys in gcc gcc-c++ make && zypper clean -a\n' \
	"$target_image" | docker build --platform "$platform" -t "$image" -
