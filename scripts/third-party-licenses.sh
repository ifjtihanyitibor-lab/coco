#!/bin/sh
# Writes the license texts of every Go module compiled into coco to the file
# given as $1 (default build/THIRD_PARTY_LICENSES). Their licenses (MIT, BSD,
# Apache-2.0) ask for this text to ship with the binaries: GoReleaser runs this
# before a release and puts the file into every archive and .deb.
set -eu
out=${1:-build/THIRD_PARTY_LICENSES}
mkdir -p "$(dirname "$out")"
self=$(go list -m)
{
	echo "coco includes the following third-party Go modules."
	echo
	go list -deps -f '{{with .Module}}{{.Path}} {{.Version}} {{.Dir}}{{end}}' ./... | sort -u |
		while read -r path ver dir; do
			[ "$path" = "$self" ] && continue
			lic=$(find "$dir" -maxdepth 1 -type f \( -iname 'LICENSE*' -o -iname 'COPYING*' \) | sort | head -n 1)
			[ -n "$lic" ] || { echo "no license file in $path" >&2; exit 1; }
			echo "================================================================================"
			echo "$path $ver"
			echo "================================================================================"
			echo
			cat "$lic"
			echo
		done
} >"$out"
echo "wrote $out"
