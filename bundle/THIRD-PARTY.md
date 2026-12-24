# Third-party software

What `wine.img` holds, under which licenses, and where its source is. Every
program that imports this package carries it. The code of this repository is
MIT licensed ([LICENSE](LICENSE)).

The license texts are in the image, in `/usr/share/licenses` (for a Windows
program `Z:\usr\share\licenses`), so that they go where the image goes. Its
parts are separate files of the image's file system, and
[wine-image](https://github.com/goccy/wine-image), which builds `wine.img`,
makes an image with others in their place.

The source of all of it is also in `sources.tar` of the wine-image release the
file is from.

## Wine

Wine 12.0-rc3 as [Hangover 12.0-rc3](https://github.com/AndreRH/hangover/releases/tag/hangover-12.0-rc3)
builds it: LGPL-2.1-or-later, with libraries under their own licenses in its
DLLs. The image has it without debug information, import libraries and what it
needs for 32-bit programs, displays, sound and devices.

- Source: [AndreRH/wine at 4ddf1ba1](https://github.com/AndreRH/wine/tree/4ddf1ba125d126a583e064172e1c114a3f0e6de0),
  with its libraries in `libs/`.
- Packaging: [AndreRH/hangover](https://github.com/AndreRH/hangover/tree/hangover-12.0-rc3), `.packaging/debian13`.
- License texts: `/usr/share/licenses/wine`. SQLite (`winsqlite3.dll`) has
  none: it is in the public domain.

## FEX

`libarm64ecfex.dll` and `libarm64ecfex.so`, from the same release: MIT, with
parts under other permissive licenses.

- Source: [AndreRH/FEX at d4cfb137](https://github.com/AndreRH/FEX/tree/d4cfb1374afbbda8f3c81bd447eea2c76f41fcc7)
  and its submodules.
- License texts: `/usr/share/licenses/fex`: FEX, cephes, tiny-json, SoftFloat
  (in the source file there), and in `submodules` cpp-optparse, fmt, range-v3,
  rpmalloc, unordered_dense, vixl and xxHash. The C++ library in it is LLVM's,
  under the license in `/usr/share/licenses/wine/libs/c++`.

## Debian packages

Libraries and files of Debian 13, among them glibc, GnuTLS, GMP, Nettle,
libunistring and libidn2 (LGPL), FreeType, Fontconfig and the GCC runtime
libraries (GPL with the runtime library exception).

- Names, versions and source packages: `/usr/share/licenses/debian/packages.tsv`.
- Source: `deb-src` of
  [snapshot.debian.org at 20261218T000000Z](https://snapshot.debian.org/archive/debian/20261218T000000Z/),
  by the source package and version of that list.
- License texts: `/usr/share/licenses/debian`, a file a package, and the texts
  they refer to in `common-licenses`.

## Go modules

`github.com/klauspost/compress` (BSD-3-Clause, and others for parts of it),
which decompresses the image, is in every program that imports this package:
its license is
[LICENSE](https://github.com/klauspost/compress/blob/v1.21.0/LICENSE).
