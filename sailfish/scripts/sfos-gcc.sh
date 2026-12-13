#!/usr/bin/env bash
# sfos-gcc.sh - the C compiler of the Sailfish OS build environment, for
# `go build` on the host: CC=sailfish/scripts/sfos-gcc.sh lets cgo and the
# external linker run gcc (aarch64, glibc of Sailfish OS 5.1) in the
# container. Every path go passes must exist in the container under the same
# name, so the caller lists the directories to share in SFOS_GCC_MOUNTS
# (colon separated; the current directory is always shared).
#
# Environment:
#   SFOS_IMAGE       build image (default sfos-build:5.1.0.11-aarch64)
#   SFOS_GCC_MOUNTS  directories to share, e.g. "$repo:$(go env GOROOT)"
set -euo pipefail

image=${SFOS_IMAGE:-sfos-build:5.1.0.11-aarch64}
args=(-v "$PWD:$PWD")
IFS=: read -ra dirs <<<"${SFOS_GCC_MOUNTS:-}"
for d in "${dirs[@]}"; do
	[[ -n "$d" && "$d" != "$PWD" ]] && args+=(-v "$d:$d")
done
exec docker run --rm -i --platform linux/arm64 "${args[@]}" -w "$PWD" "$image" gcc "$@"
