#!/bin/bash
# Installs the Debian libraries Wine needs, and unpacks Wine into /build/wine:
# Hangover (Wine with FEX) for arm64, WineHQ's build for amd64.
set -euo pipefail

# The Debian archive as it was when the base image was made.
snapshot=20261218T000000Z
hangover=12.0-rc3
hangover_sha256=0dd5089160a469ed511f8ba9fa73399126247be03638429df5d4009ffae14940
winehq=12.0~rc3~trixie-1
winehq_sha256=599640d270d1e26eac268f562a262892a91c42c2d94460a95eb4a8f2ea0db8d3
winehq_amd64_sha256=9f5ccec67a6a76249d3e482b0e83c4904347260f0adafc2d287425529bc01af4

cat > /etc/apt/sources.list.d/debian.sources <<EOF
Types: deb deb-src
URIs: http://snapshot.debian.org/archive/debian/$snapshot
Suites: trixie trixie-updates
Components: main
Check-Valid-Until: no
Signed-By: /usr/share/keyrings/debian-archive-keyring.pgp

Types: deb deb-src
URIs: http://snapshot.debian.org/archive/debian-security/$snapshot
Suites: trixie-security
Components: main
Check-Valid-Until: no
Signed-By: /usr/share/keyrings/debian-archive-keyring.pgp
EOF

export DEBIAN_FRONTEND=noninteractive
apt-get -q -o Acquire::Retries=5 update

# In the image: Wine is linked with some of these and opens the others when it
# needs them (FreeType and Fontconfig for fonts, GnuTLS for TLS and
# certificates).
apt-get -q -y -o Acquire::Retries=5 install --no-install-recommends \
	libstdc++6 libfreetype6 libfontconfig1 libgnutls30t64 ca-certificates

# Only for the build.
apt-get -q -y -o Acquire::Retries=5 install --no-install-recommends curl llvm binutils

mkdir /build/debs /build/unpacked
case $(uname -m) in
aarch64)
	curl -fsSL --retry 5 -o /build/hangover.tar \
		"https://github.com/AndreRH/hangover/releases/download/hangover-$hangover/hangover_${hangover}_debian13_trixie_arm64.tar"
	echo "$hangover_sha256  /build/hangover.tar" | sha256sum -c
	tar xf /build/hangover.tar -C /build/debs
	dpkg-deb -x /build/debs/hangover-wine_*.deb /build/unpacked
	dpkg-deb -x /build/debs/hangover-libarm64ecfex_*.deb /build/unpacked
	mv /build/unpacked/usr /build/wine
	;;
x86_64)
	pool=https://dl.winehq.org/wine-builds/debian/pool/main/w/wine
	curl -fsSL --retry 5 -o /build/debs/wine.deb "$pool/wine-devel_${winehq}_amd64.deb"
	curl -fsSL --retry 5 -o /build/debs/wine-amd64.deb "$pool/wine-devel-amd64_${winehq}_amd64.deb"
	sha256sum -c <<-EOF
		$winehq_sha256  /build/debs/wine.deb
		$winehq_amd64_sha256  /build/debs/wine-amd64.deb
	EOF
	dpkg-deb -x /build/debs/wine.deb /build/unpacked
	dpkg-deb -x /build/debs/wine-amd64.deb /build/unpacked
	mv /build/unpacked/opt/wine-devel /build/wine
	;;
*)
	echo "no Wine for $(uname -m)" >&2
	exit 1
	;;
esac
