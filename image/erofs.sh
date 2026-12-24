#!/bin/bash
# Makes the EROFS file system /build/wine.erofs of /rootfs.
set -euo pipefail

apt-get -q -y -o Acquire::Retries=5 install --no-install-recommends erofs-utils

# Equal chunks of 4 KiB are kept once. It is not compressed: seekable does that
# for the release. The files keep their times, which Wine compares, and the
# file system has no time or UUID of its own: the same files make the same
# file system.
mkfs.erofs --quiet -T0 --mkfs-time -Uclear --chunksize=4096 /build/wine.erofs /rootfs
