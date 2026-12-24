#!/bin/bash
# Installs the Debian libraries Wine needs, and unpacks Hangover (Wine with
# FEX) into /hangover.
set -euo pipefail

# The Debian archive as it was when the base image was made.
snapshot=20261218T000000Z
hangover=12.0-rc3
hangover_sha256=0dd5089160a469ed511f8ba9fa73399126247be03638429df5d4009ffae14940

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
apt-get -q -y -o Acquire::Retries=5 install --no-install-recommends curl llvm

curl -fsSL --retry 5 -o /build/hangover.tar \
	"https://github.com/AndreRH/hangover/releases/download/hangover-$hangover/hangover_${hangover}_debian13_trixie_arm64.tar"
echo "$hangover_sha256  /build/hangover.tar" | sha256sum -c

mkdir /build/debs /hangover
tar xf /build/hangover.tar -C /build/debs
dpkg-deb -x /build/debs/hangover-wine_*.deb /hangover
dpkg-deb -x /build/debs/hangover-libarm64ecfex_*.deb /hangover
