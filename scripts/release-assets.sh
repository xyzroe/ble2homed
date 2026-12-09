#!/bin/sh
# Collect the CI build artifacts into one release directory.
#
#   scripts/release-assets.sh <artifacts-dir> <out-dir>
#
# Copies every *.tar.gz, *.ipk, *.apk and *.deb from <artifacts-dir> (any depth) and
# configs/homed-ble.conf to <out-dir>, writes <out-dir>/SHA256SUMS and prints a
# Markdown table of binary and archive sizes (from the size-*.txt files of the
# build jobs) to stdout.
set -eu

if [ "$#" -ne 2 ]; then
	sed -n '2,9p' "$0" >&2
	exit 2
fi
IN=$1
OUT=$2
mkdir -p "$OUT"

find "$IN" -type f \( -name '*.tar.gz' -o -name '*.ipk' -o -name '*.apk' -o -name '*.deb' \) -exec cp {} "$OUT/" \;
cp configs/homed-ble.conf "$OUT/"

(
	cd "$OUT"
	rm -f SHA256SUMS
	# Every file except SHA256SUMS itself, sorted for a stable order.
	find . -maxdepth 1 -type f ! -name SHA256SUMS | sed 's|^\./||' | LC_ALL=C sort |
		while IFS= read -r f; do sha256sum "$f"; done > SHA256SUMS.tmp
	mv SHA256SUMS.tmp SHA256SUMS
)

echo "| Target | Binary | Archive (.tar.gz) |"
echo "|---|---:|---:|"
find "$IN" -type f -name 'size-*.txt' -exec cat {} + | LC_ALL=C sort |
	awk -F'|' '{ printf "| %s | %.1f MiB | %.1f MiB |\n", $1, $2 / 1048576, $3 / 1048576 }'
