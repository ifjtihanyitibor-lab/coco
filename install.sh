#!/bin/sh
# ccmc installer for Linux and macOS (amd64, arm64).
#
#   curl -fsSL https://raw.githubusercontent.com/ifjtihanyitibor-lab/ccmc/main/install.sh | sh
#
# CCMC_VERSION=v0.1.0   install that release instead of the latest
# CCMC_BIN_DIR=/path    install there (default ~/.local/bin)
# GITHUB_TOKEN=...      download through the API, for a private repository
#                       (e.g. GITHUB_TOKEN=$(gh auth token) sh install.sh)
#
# Downloaded with curl, the macOS binary gets no quarantine flag, so it runs
# without an Apple Developer signature.
set -eu

REPO=ifjtihanyitibor-lab/ccmc
BIN_DIR=${CCMC_BIN_DIR:-$HOME/.local/bin}
VERSION=${CCMC_VERSION:-latest}

die() { echo "ccmc install: $*" >&2; exit 1; }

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

asset=ccmc_${os}_${arch}.tar.gz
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

echo "ccmc: downloading $asset ($VERSION)"
fetch "$asset" "$tmp/$asset"
fetch checksums.txt "$tmp/checksums.txt"

want=$(grep " $asset\$" "$tmp/checksums.txt" | cut -d' ' -f1)
if command -v sha256sum >/dev/null; then
	got=$(sha256sum "$tmp/$asset" | cut -d' ' -f1)
else
	got=$(shasum -a 256 "$tmp/$asset" | cut -d' ' -f1)
fi
[ -n "$want" ] && [ "$want" = "$got" ] || die "checksum mismatch for $asset"

tar -xzf "$tmp/$asset" -C "$tmp" ccmc
mkdir -p "$BIN_DIR"
install -m 755 "$tmp/ccmc" "$BIN_DIR/ccmc"
[ "$os" = darwin ] && xattr -d com.apple.quarantine "$BIN_DIR/ccmc" 2>/dev/null || true

echo "ccmc: installed $("$BIN_DIR/ccmc" -version) to $BIN_DIR/ccmc"
case ":$PATH:" in
*":$BIN_DIR:"*) ;;
*) echo "ccmc: add $BIN_DIR to your PATH, e.g. echo 'export PATH=\"$BIN_DIR:\$PATH\"' >> ~/.profile" ;;
esac
