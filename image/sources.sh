#!/bin/bash
# Downloads the source of what is in /rootfs into /sources: the Debian source
# packages, and Wine: for arm64 with FEX, its submodules and Hangover, which
# builds both, for amd64 as WineHQ's source package.
set -euo pipefail

mkdir -p /sources/debian
cd /sources/debian
tail -n +2 /rootfs/usr/share/licenses/debian/packages.tsv | cut -f 3,4 | sort -u > /build/sources.txt
while read -r source version; do
	apt-get -q -o Acquire::Retries=5 source --download-only "$source=$version"
done < /build/sources.txt

case $(uname -m) in
aarch64)
	while read -r repository ref; do
		curl -fsSL --retry 5 -o "/sources/${repository#*/}-${ref##*/}.tar.gz" \
			"https://github.com/$repository/archive/$ref.tar.gz"
	done <<-EOS
		AndreRH/hangover refs/tags/hangover-12.0-rc3
		AndreRH/wine 4ddf1ba125d126a583e064172e1c114a3f0e6de0
		AndreRH/FEX d4cfb1374afbbda8f3c81bd447eea2c76f41fcc7
		$(cut -d ' ' -f 1,2 /build/fex-submodules.txt)
	EOS
	;;
x86_64)
	mkdir /sources/winehq
	cd /sources/winehq
	for file in wine_12.0~rc3~trixie-1.dsc wine_12.0~rc3~trixie-1.debian.tar.xz wine_12.0~rc3~trixie.orig.tar.gz; do
		curl -fsSL --retry 5 -O "https://dl.winehq.org/wine-builds/debian/pool/main/w/wine/$file"
	done
	sha256sum -c <<-EOS
		9a15989a2330f4c5214344aa02afee3c455d37ce10c02f29dbacd32382619501  wine_12.0~rc3~trixie-1.dsc
		9c665efa1ed125fc8bb8fef964639a14f81dae1ff1aa57a3f0522cd5d7bc6457  wine_12.0~rc3~trixie-1.debian.tar.xz
		200845032cb743d42039e18bd7242490de4b412353bcab3289f3e7a3a5cc87af  wine_12.0~rc3~trixie.orig.tar.gz
	EOS
	;;
esac
