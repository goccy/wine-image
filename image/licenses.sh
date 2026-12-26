#!/bin/bash
# Collects the licenses of what is in /rootfs into /rootfs/usr/share/licenses.
set -euo pipefail

case $(uname -m) in
aarch64)
	# Hangover's submodules at its release (packages.sh).
	wine=https://raw.githubusercontent.com/AndreRH/wine/4ddf1ba125d126a583e064172e1c114a3f0e6de0
	fex=https://raw.githubusercontent.com/AndreRH/FEX/d4cfb1374afbbda8f3c81bd447eea2c76f41fcc7
	;;
x86_64)
	# The tag wine-12.0-rc3, which WineHQ's packages are built from.
	wine=https://raw.githubusercontent.com/wine-mirror/wine/c8cb72863a2413b76c292ed9f2bd79cfcd1ecb32
	fex=
	;;
esac

licenses=/rootfs/usr/share/licenses
mkdir -p $licenses/debian

# The Debian packages the files of /rootfs are from.
while read -r library; do
	file=$(readlink -f "$library")
	# A package may have the file by its path from before /usr was merged.
	dpkg -S "$file" || dpkg -S "${file#/usr}"
done < /build/libraries.txt > /build/owners.txt
sed 's/:.*//' /build/owners.txt > /build/packages.txt
printf '%s\n' base-files base-passwd ca-certificates fontconfig-config libc-bin >> /build/packages.txt
sort -u -o /build/packages.txt /build/packages.txt

printf 'package\tversion\tsource\tsource version\n' > $licenses/debian/packages.tsv
while read -r package; do
	# shellcheck disable=SC2016
	dpkg-query -W -f '${Package}\t${Version}\t${source:Package}\t${source:Version}\n' "$package" >> $licenses/debian/packages.tsv
	cp -L "/usr/share/doc/$package/copyright" "$licenses/debian/$package.txt"
done < /build/packages.txt
# The texts those files refer to.
cp -rL /usr/share/common-licenses $licenses/debian/

# Wine and the libraries in its DLLs.
for path in AUTHORS COPYING.LIB LICENSE \
	libs/c++/LICENSE.TXT libs/c++abi/LICENSE.TXT libs/capstone/LICENSE.TXT \
	libs/capstone/LICENSE_LLVM.TXT libs/compiler-rt/LICENSE.TXT libs/faudio/LICENSE \
	libs/ffmpeg/LICENSE.md libs/fluidsynth/AUTHORS libs/fluidsynth/COPYING.md \
	libs/gsm/COPYRIGHT libs/icucommon/LICENSE libs/icui18n/LICENSE libs/jpeg/LICENSE \
	libs/jxr/LICENSE libs/lcms2/AUTHORS libs/lcms2/COPYING libs/ldap/COPYRIGHT \
	libs/ldap/LICENSE libs/mpg123/AUTHORS libs/mpg123/LICENSE libs/musl/COPYRIGHT \
	libs/png/AUTHORS libs/png/LICENSE libs/symcrypt/LICENSE.txt libs/tiff/COPYRIGHT \
	libs/unwind/LICENSE.TXT libs/vkd3d/AUTHORS libs/vkd3d/COPYING libs/xml2/AUTHORS \
	libs/xml2/COPYING libs/xslt/AUTHORS libs/xslt/COPYING libs/zlib/LICENSE; do
	curl -fsSL --retry 5 --create-dirs -o "$licenses/wine/$path" "$wine/$path"
done

if [ -z "$fex" ]; then
	exit
fi
# FEX. SoftFloat's license is in each of its files.
for path in LICENSE FEXCore/LICENSE External/cephes/LICENSE External/tiny-json/LICENSE \
	External/SoftFloat-3e/src/extF80_add.c; do
	curl -fsSL --retry 5 --create-dirs -o "$licenses/fex/$path" "$fex/$path"
done
# FEX's submodules: the repository, the commit, the file with the license.
while read -r repository commit path; do
	curl -fsSL --retry 5 --create-dirs -o "$licenses/fex/submodules/${repository#*/}/$path" \
		"https://raw.githubusercontent.com/$repository/$commit/$path"
done < /build/fex-submodules.txt
