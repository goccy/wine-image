#!/bin/bash
# Copies what the image needs into /rootfs: Wine, without 32-bit programs and
# debug information, and the libraries it uses.
set -euo pipefail

from=/hangover/usr
to=/rootfs/usr
lib=lib/aarch64-linux-gnu

mkdir -p /rootfs/dev /rootfs/proc /rootfs/sys /rootfs/root /rootfs/etc/ssl/certs
mkdir -p $to/bin $to/share $to/lib/locale $to/$lib
mkdir -p $to/lib/wine/aarch64-windows $to/lib/wine/aarch64-unix
mkdir -m 1777 /rootfs/tmp
ln -s usr/bin /rootfs/bin
ln -s usr/lib /rootfs/lib

# The programs and DLLs of Windows: all but the import libraries (*.a) and the
# two DLLs that run 32-bit programs.
for file in "$from"/lib/wine/aarch64-windows/*; do
	name=${file##*/}
	case $name in
	*.a | libwow64fex.dll | wowbox64.dll) ;;
	*) llvm-strip --strip-debug -o "$to/lib/wine/aarch64-windows/$name" "$file" ;;
	esac
done

# The Linux side of the DLLs. Not here: display, sound, video, cameras,
# scanners, USB, Bluetooth and Kerberos, whose libraries the image does not
# have.
for name in wine wine-preloader avicap32.so crypt32.so ctapi32.so dnsapi.so dwrite.so \
	libarm64ecfex.so localspl.so mountmgr.so msv1_0.so netapi32.so nsiproxy.so ntdll.so \
	odbc32.so qcap.so secur32.so win32u.so wined3d.so wineps.so winspool.so ws2_32.so; do
	cp -p "$from/lib/wine/aarch64-unix/$name" $to/lib/wine/aarch64-unix/
done
cp -p $from/bin/wine $from/bin/wineserver $to/bin/
# With its times: Wine updates a prefix that was made with a wine.inf of
# another time.
cp -a $from/share/wine $to/share/

# The libraries those files are linked with, and the ones Wine opens by name
# with what they are linked with.
opened="/usr/$lib/libfreetype.so.6 /usr/$lib/libfontconfig.so.1 /usr/$lib/libgnutls.so.30"
# Wine's own (ntdll.so, win32u.so) are linked with by name, and are there.
export LD_LIBRARY_PATH=$to/lib/wine/aarch64-unix
# shellcheck disable=SC2086
ldd $to/bin/* $to/lib/wine/aarch64-unix/*.so $opened > /build/ldd.txt
unset LD_LIBRARY_PATH
if grep "not found" /build/ldd.txt; then
	exit 1
fi
awk '$2 == "=>" && $3 !~ "^/rootfs/" { print $3 }' /build/ldd.txt > /build/linked.txt
# shellcheck disable=SC2086
printf '%s\n' $opened >> /build/linked.txt
sort -u /build/linked.txt > /build/libraries.txt
while read -r library; do
	cp -L "$library" $to/$lib/
done < /build/libraries.txt
cp -L /lib/ld-linux-aarch64.so.1 $to/lib/

cp -a /usr/lib/locale/C.utf8 $to/lib/locale/
cp -a /usr/share/fontconfig $to/share/
cp -a /etc/fonts /etc/passwd /etc/group /etc/nsswitch.conf /rootfs/etc/
cp -L /etc/ssl/certs/ca-certificates.crt /rootfs/etc/ssl/certs/
echo "127.0.0.1 localhost" > /rootfs/etc/hosts
