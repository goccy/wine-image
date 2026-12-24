# wine-image

A small Linux image (arm64) with Wine that runs 64-bit Windows programs, for
arm64 and for x64.

- **Wine 12.0-rc3** as [Hangover](https://github.com/AndreRH/hangover) builds
  it, with all of its 64-bit DLLs, and **FEX**, which runs x64 programs.
- A `C:` drive and a registry that are ready to use, in `/wine`.
- Wine's fonts, GnuTLS for TLS, and root certificates.
- No shell, no 32-bit programs, no display and no sound. Programs can make
  windows, get their messages and draw into bitmaps; nothing is shown.

## Releases

A release has the image as `wine.erofs.zst` (about 80 MB), and `sources.tar`,
the source of the software in it.

`wine.erofs.zst` is an [EROFS](https://docs.kernel.org/filesystems/erofs.html)
file system, which Linux mounts, compressed in zstd's
[seekable format](https://github.com/facebook/zstd/blob/dev/contrib/seekable_format/zstd_seekable_compression_format.md):
independent frames of 4 MiB, with a table of them at the end. A program can
read any part of the file system without decompressing the rest, and `zstd -d`
decompresses all of it.

Programs in it are to be run so:

| | |
|---|---|
| Program | `/usr/bin/wine`, with the Windows program and its arguments |
| Environment | `PATH=/usr/bin HOME=/root LANG=C.UTF-8 WINEPREFIX=/wine WINEDEBUG=-all` |
| Working directory | `/wine/drive_c` |

The files must keep their times (Wine makes the prefix anew if `wine.inf` has
another), and `/wine`, `/root` and `/tmp` must be writable, for example by an
overlay.

### Verifying a release

A tag `v*` runs `.github/workflows/release.yml`, which builds the files from the
tag's source on GitHub's runner. Both have a build provenance attestation:
GitHub's signed statement of the repository, the workflow and the commit a file
was built from.

```console
$ gh attestation verify wine.erofs.zst \
    --repo goccy/wine-image \
    --signer-workflow goccy/wine-image/.github/workflows/release.yml \
    --deny-self-hosted-runners
```

It says that the file was built here, from this source. It says nothing of
what the build downloads: Wine and FEX are the binaries of Hangover's release,
fixed by their hash in `image/packages.sh`, and the libraries are Debian's
packages, which apt verifies with Debian's keys, of the date set there.

A build made again is not the same to the byte, so that comparing hashes with a
build of one's own does not stand in for the attestation.

## Building

With a Docker that runs arm64 images, Go and zstd:

```console
$ make
$ docker run --rm wine-image cmd /c ver
$ docker run --rm -v "$PWD:/work" wine-image 'Z:\work\program.exe'
```

- `image/` has the Dockerfile and a script for each step: Debian's libraries
  and Hangover's Wine (`packages.sh`), the root file system (`rootfs.sh`), the
  Wine prefix (`prefix.sh`) and the licenses (`licenses.sh`), and for a release
  the file system in a file (`erofs.sh`) and the sources (`sources.sh`).
- `cmd/seekable/` compresses the file system.
- `cmd/probe/` is the Windows program that tests the image.

## License

What is written here is under the [MIT license](LICENSE). The image is other
projects' software under their licenses: see [THIRD-PARTY.md](THIRD-PARTY.md).
