#!/bin/bash
# Makes the Wine prefix (the C: drive and the registry) /rootfs/wine, with the
# Wine of /rootfs.
set -euo pipefail

# Run Wine from where it will be in the image: the prefix has paths of it.
cp -a /rootfs/usr/lib/wine /usr/lib/
cp -a /rootfs/usr/share/wine /usr/share/
cp -a /rootfs/usr/bin/wine /rootfs/usr/bin/wineserver /usr/bin/

export HOME=/root LANG=C.UTF-8 WINEPREFIX=/wine WINEDEBUG=-all
wine wineboot -i
# There is no display: windows exist and get messages, and are not drawn.
wine reg add 'HKCU\Software\Wine\Drivers' /v Graphics /d null /f
wineserver -w

cp -a /wine /rootfs/
# system32 has copies of Wine's DLLs: keep one file of each.
hardlink --ignore-time --ignore-mode /rootfs/usr/lib/wine /rootfs/wine/drive_c/windows
