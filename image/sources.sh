#!/bin/bash
# Downloads the source of what is in /rootfs into /sources: the Debian source
# packages, Wine, FEX with its submodules, and Hangover, which builds both.
set -euo pipefail

mkdir -p /sources/debian
cd /sources/debian
tail -n +2 /rootfs/usr/share/licenses/debian/packages.tsv | cut -f 3,4 | sort -u > /build/sources.txt
while read -r source version; do
	apt-get -q -o Acquire::Retries=5 source --download-only "$source=$version"
done < /build/sources.txt

while read -r repository ref; do
	curl -fsSL --retry 5 -o "/sources/${repository#*/}-${ref##*/}.tar.gz" \
		"https://github.com/$repository/archive/$ref.tar.gz"
done <<EOS
AndreRH/hangover refs/tags/hangover-12.0-rc3
AndreRH/wine 4ddf1ba125d126a583e064172e1c114a3f0e6de0
AndreRH/FEX d4cfb1374afbbda8f3c81bd447eea2c76f41fcc7
$(cut -d ' ' -f 1,2 /build/fex-submodules.txt)
EOS
