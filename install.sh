#!/bin/sh
# coco (Conversation Commander) installer for Linux and macOS (amd64, arm64).
#
#   curl -fsSL https://raw.githubusercontent.com/ifjtihanyitibor-lab/coco/main/install.sh | sh
#
# COCO_VERSION=v0.1.0   install that release instead of the latest
# COCO_BIN_DIR=/path    install there (default ~/.local/bin)
# COCO_NO_MODIFY_PATH=1 do not add the directory to your shell's PATH, only say how
# GITHUB_TOKEN=...      download through the API, for a private repository
#                       (e.g. GITHUB_TOKEN=$(gh auth token) sh install.sh)
#
# Downloaded with curl, the macOS binary gets no quarantine flag, so it runs
# without an Apple Developer signature.
set -eu

REPO=ifjtihanyitibor-lab/coco
BIN_DIR=${COCO_BIN_DIR:-$HOME/.local/bin}
VERSION=${COCO_VERSION:-latest}

die() { echo "coco install: $*" >&2; exit 1; }

case $(uname -s) in
Linux) os=linux ;;
Darwin) os=darwin ;;
*) die "unsupported system: $(uname -s)" ;;
esac
case $(uname -m) in
x86_64 | amd64) arch=amd64 ;;
aarch64 | arm64) arch=arm64 ;;
*) die "unsupported CPU: $(uname -m)" ;;
esac
command -v curl >/dev/null || die "curl is needed"

asset=coco_${os}_${arch}.tar.gz
tmp=$(mktemp -d)
trap 'rm -rf "$tmp"' EXIT

# fetch NAME FILE: one release asset
fetch() {
	if [ -n "${GITHUB_TOKEN:-}" ]; then
		if [ "$VERSION" = latest ]; then rel=latest; else rel=tags/$VERSION; fi
		[ -f "$tmp/release.json" ] ||
			curl -fsSL -H "Authorization: Bearer $GITHUB_TOKEN" \
				"https://api.github.com/repos/$REPO/releases/$rel" -o "$tmp/release.json" ||
			die "release $VERSION not found"
		# each asset object starts with its API url and has its name before the first nested object
		url=$(tr -d '\n' <"$tmp/release.json" | tr '{' '\n' | grep "\"name\": *\"$1\"" |
			sed 's/.*"url": *"\([^"]*\)".*/\1/' | head -n 1)
		[ -n "$url" ] || die "$1 is not in release $VERSION"
		curl -fsSL -H "Authorization: Bearer $GITHUB_TOKEN" -H "Accept: application/octet-stream" "$url" -o "$2"
	else
		if [ "$VERSION" = latest ]; then
			base=https://github.com/$REPO/releases/latest/download
		else
			base=https://github.com/$REPO/releases/download/$VERSION
		fi
		curl -fsSL "$base/$1" -o "$2" || die "download failed: $base/$1"
	fi
}

echo "coco: downloading $asset ($VERSION)"
fetch "$asset" "$tmp/$asset"
fetch checksums.txt "$tmp/checksums.txt"

want=$(grep " $asset\$" "$tmp/checksums.txt" | cut -d' ' -f1)
if command -v sha256sum >/dev/null; then
	got=$(sha256sum "$tmp/$asset" | cut -d' ' -f1)
else
	got=$(shasum -a 256 "$tmp/$asset" | cut -d' ' -f1)
fi
[ -n "$want" ] && [ "$want" = "$got" ] || die "checksum mismatch for $asset"

tar -xzf "$tmp/$asset" -C "$tmp" coco
mkdir -p "$BIN_DIR"
install -m 755 "$tmp/coco" "$BIN_DIR/coco"
[ "$os" = darwin ] && xattr -d com.apple.quarantine "$BIN_DIR/coco" 2>/dev/null || true

echo "coco: installed $("$BIN_DIR/coco" -version) to $BIN_DIR/coco"
# Put BIN_DIR on the PATH of the user's login shell (once), unless asked not to.
case ":$PATH:" in
*":$BIN_DIR:"*) exit 0 ;;
esac
dir=$BIN_DIR
case $BIN_DIR in "$HOME"/*) dir="\$HOME${BIN_DIR#"$HOME"}" ;; esac
case $(basename "${SHELL:-sh}") in
zsh) rc=$HOME/.zshrc line="export PATH=\"$dir:\$PATH\"" ;;
bash)
	if [ "$os" = darwin ]; then rc=$HOME/.bash_profile; else rc=$HOME/.bashrc; fi
	line="export PATH=\"$dir:\$PATH\""
	;;
fish) rc=$HOME/.config/fish/config.fish line="fish_add_path $dir" ;;
*) rc=$HOME/.profile line="export PATH=\"$dir:\$PATH\"" ;;
esac
if [ -n "${COCO_NO_MODIFY_PATH:-}" ]; then
	echo "coco: $BIN_DIR is not on your PATH; add this line to $rc:"
	echo "  $line"
	exit 0
fi
if ! grep -qsF "$line" "$rc"; then
	mkdir -p "$(dirname "$rc")"
	printf '\n# added by the coco installer\n%s\n' "$line" >>"$rc"
	echo "coco: added $BIN_DIR to your PATH in $rc"
fi
echo "coco: open a new terminal (or run: exec $(basename "${SHELL:-sh}")), then start it with: coco"
