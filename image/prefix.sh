#!/bin/bash
# Makes the Wine prefix (the C: drive and the registry) /rootfs/wine, with the
# Wine of /rootfs and as the user the programs run as: Wine takes a prefix only
# of its own user, and the registry has the paths of the user's directories.
set -euo pipefail

# Run Wine from where it will be in the image: the prefix has paths of it.
cp -a /rootfs/usr/lib/wine /usr/lib/
cp -a /rootfs/usr/share/wine /usr/share/
cp -a /rootfs/usr/bin/wine /rootfs/usr/bin/wineserver /usr/bin/

install -d -o user -g user /home/user /wine
as_user() {
	setpriv --reuid user --regid user --clear-groups \
		env HOME=/home/user LANG=C.UTF-8 WINEPREFIX=/wine WINEDEBUG=-all "$@"
}
as_user wine wineboot -i
# There is no display: windows exist and get messages, and are not drawn.
as_user wine reg add 'HKCU\Software\Wine\Drivers' /v Graphics /d null /f
as_user wineserver -w

cp -a /wine /rootfs/
# system32 has copies of Wine's DLLs: keep one file of each, the user's.
hardlink --ignore-time --ignore-mode --ignore-owner /rootfs/usr/lib/wine /rootfs/wine/drive_c/windows
chown -R -h user:user /rootfs/wine
