#!/bin/sh
# Build OpenWrt .ipk and Debian .deb packages of homed-ble for one build target.
#
#   scripts/package.sh <artifact-suffix> <binary> <version> <out-dir>
#
#   artifact-suffix  linux-amd64, linux-arm64, linux-armv7, linux-mips or linux-mipsle
#                    (other targets have no packages and are skipped)
#   binary           the cross-compiled homed-ble binary
#   version          package version, must start with a digit (e.g. 2.1.0 or
#                    2.0.0+nightly20261209.1530.abc1234)
#   out-dir          where homed-ble_<version>_<arch>.{ipk,deb} are written
#
# The packages hold the same binary; one .ipk is written for every opkg
# architecture name the binary runs on (opkg only installs packages whose
# Architecture matches `opkg print-architecture`). Run from the repository root;
# needs Go (tools/mkpkg).
set -eu

if [ "$#" -ne 4 ]; then
	sed -n '2,15p' "$0" >&2
	exit 2
fi
SUFFIX=$1
BINARY=$2
VERSION=$3
OUT=$4

# opkg architectures per Go target. GOARM=7 needs a VFP unit (all of these have
# one); mips/mipsle are built with GOMIPS=softfloat and run on any MIPS32 core.
case "$SUFFIX" in
linux-amd64)
	IPK_ARCHS="x86_64"
	DEB_ARCH="amd64"
	;;
linux-arm64)
	IPK_ARCHS="aarch64_generic aarch64_cortex-a53 aarch64_cortex-a72 aarch64_cortex-a76"
	DEB_ARCH="arm64"
	;;
linux-armv7)
	IPK_ARCHS="arm_cortex-a7_neon-vfpv4 arm_cortex-a7_vfpv4 arm_cortex-a9_neon arm_cortex-a9_vfpv3-d16 arm_cortex-a15_neon-vfpv4 arm_cortex-a5_vfpv4 arm_cortex-a8_vfpv3"
	DEB_ARCH="armhf"
	;;
linux-mips)
	IPK_ARCHS="mips_24kc mips_mips32"
	DEB_ARCH=""
	;;
linux-mipsle)
	IPK_ARCHS="mipsel_24kc mipsel_74kc mipsel_mips32"
	DEB_ARCH=""
	;;
*)
	echo "package.sh: no packages for $SUFFIX, skipping" >&2
	exit 0
	;;
esac

NAME=homed-ble
CONF=/etc/homed/homed-ble.conf
DESC="BLE to MQTT bridge for HOMEd (ble2homed): local HCI adapter and ESPHome Bluetooth proxies"
HOMEPAGE="https://github.com/avaksru/ble2homed"

ROOT=$(pwd)
TMP=$(mktemp -d)
trap 'rm -rf "$TMP"' EXIT INT TERM
mkdir -p "$OUT"

# stage <dir>: files common to both formats.
stage() {
	mkdir -p "$1/usr/bin" "$1/etc/homed" "$1/usr/share/homed-web"
	cp "$BINARY" "$1/usr/bin/$NAME"
	chmod 755 "$1/usr/bin/$NAME"
	cp "$ROOT/configs/homed-ble.conf" "$1$CONF"
	chmod 644 "$1$CONF"
	cp -R "$ROOT/homed-web/plugin" "$1/usr/share/homed-web/"
}

(cd "$ROOT" && go build -o "$TMP/mkpkg" ./tools/mkpkg)

stage "$TMP/ipk"
mkdir -p "$TMP/ipk/etc/init.d"
cp "$ROOT/packaging/openwrt/homed-ble.init" "$TMP/ipk/etc/init.d/$NAME"
chmod 755 "$TMP/ipk/etc/init.d/$NAME"
for arch in $IPK_ARCHS; do
	"$TMP/mkpkg" -format ipk -root "$TMP/ipk" -scripts "$ROOT/packaging/openwrt" \
		-name "$NAME" -version "$VERSION" -arch "$arch" -conffiles "$CONF" \
		-description "$DESC" -homepage "$HOMEPAGE" \
		-out "$OUT/${NAME}_${VERSION}_${arch}.ipk"
	echo "$OUT/${NAME}_${VERSION}_${arch}.ipk"
done

if [ -n "$DEB_ARCH" ]; then
	stage "$TMP/deb"
	mkdir -p "$TMP/deb/lib/systemd/system"
	cp "$ROOT/packaging/systemd/homed-ble.service" "$TMP/deb/lib/systemd/system/"
	chmod 644 "$TMP/deb/lib/systemd/system/homed-ble.service"
	"$TMP/mkpkg" -format deb -root "$TMP/deb" -scripts "$ROOT/packaging/debian" \
		-name "$NAME" -version "$VERSION" -arch "$DEB_ARCH" -conffiles "$CONF" \
		-description "$DESC" -homepage "$HOMEPAGE" \
		-out "$OUT/${NAME}_${VERSION}_${DEB_ARCH}.deb"
	echo "$OUT/${NAME}_${VERSION}_${DEB_ARCH}.deb"
fi
