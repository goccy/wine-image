# wine-image

Small Linux images with Wine that run 64-bit Windows programs:

| Image | Runs programs for | Wine 12.0-rc3, with all of its 64-bit DLLs |
|---|---|---|
| arm64 | arm64, and x64 through **FEX** | as [Hangover](https://github.com/AndreRH/hangover) builds it |
| amd64 | x64 | as [WineHQ](https://www.winehq.org/) builds it |

Both have:

- A `C:` drive and a registry that are ready to use, in `/wine`.
- Wine's fonts, GnuTLS for TLS, and root certificates.
- No shell, no 32-bit programs, no display and no sound. Programs can make
  windows, get their messages and draw into bitmaps; nothing is shown.

## Releases

A release has the images as `wine-arm64.erofs.zst` and `wine-amd64.erofs.zst`,
and the source of the software in them as `sources-arm64.tar` and
`sources-amd64.tar`.

An image is an [EROFS](https://docs.kernel.org/filesystems/erofs.html) file
system, which Linux mounts, compressed in zstd's
[seekable format](https://github.com/facebook/zstd/blob/dev/contrib/seekable_format/zstd_seekable_compression_format.md):
independent frames of 4 MiB, with a table of them at the end. A program can
read any part of the file system without decompressing the rest, and `zstd -d`
decompresses all of it.

Programs in it are to be run so:

| | |
|---|---|
| Program | `/usr/bin/wine`, with the Windows program and its arguments |
| User | `user`, 1000, with the group 1000 |
| Environment | `PATH=/usr/bin HOME=/home/user LANG=C.UTF-8 WINEPREFIX=/wine WINEDEBUG=-all` |
| Working directory | `/wine/drive_c` |

The files must keep their owners (Wine takes a prefix only of its own user) and
times (it makes the prefix anew if `wine.inf` has another), and `/wine`,
`/home/user` and `/tmp` must be writable, for example by an overlay.

As that user, and not as root, a program is refused what a file's attributes and
access list deny it. It is an administrator to Windows programs, and can change
all of the `C:` drive. Two things are for a user of Linux to allow: files that are
mounted have to be the user's to be written, and ports below 1024 need the sysctl
`net.ipv4.ip_unprivileged_port_start=0`, which Docker sets.

### Verifying a release

A tag `v*` runs `.github/workflows/release.yml`, which builds the files from the
tag's source on GitHub's runners. Each has a build provenance attestation:
GitHub's signed statement of the repository, the workflow and the commit a file
was built from.

```console
$ gh attestation verify wine-arm64.erofs.zst \
    --repo goccy/wine-image \
    --signer-workflow goccy/wine-image/.github/workflows/release.yml \
    --deny-self-hosted-runners
```

It says that the file was built here, from this source. It says nothing of
what the build downloads: Wine and FEX are the binaries of Hangover's release
and of WineHQ's packages, fixed by their hash in `image/packages.sh`, and the
libraries are Debian's packages, which apt verifies with Debian's keys, of the
date set there.

A build made again is not the same to the byte, so that comparing hashes with a
build of one's own does not stand in for the attestation.

## Building

With Docker on a machine of the image's architecture (Wine for x64 crashes in
QEMU's user mode emulation), Go and zstd:

```console
$ make ARCH=arm64
$ docker run --rm wine-image-arm64 cmd /c ver
$ docker run --rm -v "$PWD:/work" wine-image-arm64 'Z:\work\program.exe'
```

- `image/` has the Dockerfile and a script for each step: Debian's libraries
  and Wine (`packages.sh`), the root file system (`rootfs.sh`), the
  Wine prefix (`prefix.sh`) and the licenses (`licenses.sh`), and for a release
  the file system in a file (`erofs.sh`) and the sources (`sources.sh`).
- `cmd/seekable/` compresses the file system.
- `cmd/probe/` is the Windows program that tests the image.

## License

What is written here is under the [MIT license](LICENSE). The image is other
projects' software under their licenses: see [THIRD-PARTY.md](THIRD-PARTY.md).
