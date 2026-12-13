#!/usr/bin/env bash
# prepare-ebiten.sh - recreates the Ebitengine that gift's Sailfish OS build
# needs: the module version go.mod requires, copied out of the module cache
# and patched with sailfish/ebiten-sailfish.patch (the `sailfish` build tag:
# Ebitengine's host driven mobile path on Linux).
#
#   sailfish/scripts/prepare-ebiten.sh [destination]
#
# The destination defaults to $EBITEN_SAILFISH_DIR or ~/sfos-eval/ebiten-sailfish
# and is replaced. Nothing is downloaded: the module must be in the cache,
# which any build of gift puts it in. The path of the result is printed last.
set -euo pipefail

repo=$(cd "$(dirname "$0")/../.." && pwd)
dest=${1:-${EBITEN_SAILFISH_DIR:-$HOME/sfos-eval/ebiten-sailfish}}
patch="$repo/sailfish/ebiten-sailfish.patch"

version=$(cd "$repo" && go list -m -f '{{.Version}}' github.com/hajimehoshi/ebiten/v2)
src="$(go env GOMODCACHE)/github.com/hajimehoshi/ebiten/v2@$version"
if [[ ! -d "$src" ]]; then
	echo "prepare-ebiten: $src is not in the module cache; run 'go mod download' in $repo" >&2
	exit 1
fi
if [[ "$version" != "v2.10.5" ]]; then
	echo "prepare-ebiten: warning: the patch was made against v2.10.5, go.mod requires $version" >&2
fi

rm -rf "$dest"
mkdir -p "$(dirname "$dest")"
cp -R "$src" "$dest"
chmod -R u+w "$dest"
# git apply understands the renames in the patch. Inside a git work tree (a
# dotfiles repository in $HOME, a checkout) it would resolve the patch's paths
# against that tree's top level, skip every file and still succeed; the
# ceiling keeps it from looking above $dest.
GIT_CEILING_DIRECTORIES="$(cd "$(dirname "$dest")" && pwd)" git -C "$dest" apply --whitespace=nowarn "$patch"
# The patch must have taken: files it adds and renames exist, those it
# renames away do not.
for f in internal/ui/ui_sailfish.go exp/textinput/textinput_hostdriver.go mobile/ebitenmobileview/view_sailfish.go; do
	if [[ ! -f "$dest/$f" ]]; then
		echo "prepare-ebiten: the patch did not apply to $dest ($f is missing)" >&2
		exit 1
	fi
done
if [[ -e "$dest/exp/textinput/textinput_android.go" ]]; then
	echo "prepare-ebiten: the patch did not apply to $dest (textinput_android.go is still there)" >&2
	exit 1
fi
echo "$dest"
