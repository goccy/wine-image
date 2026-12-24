# wine-image

A small Linux image (arm64) with Wine that runs 64-bit Windows programs, for
arm64 and for x64.

- **Wine 12.0-rc3** as [Hangover](https://github.com/AndreRH/hangover) builds
  it, with all of its 64-bit DLLs, and **FEX**, which runs x64 programs.
- A `C:` drive and a registry that are ready to use, in `/wine`.
- Wine's fonts, GnuTLS for TLS, and root certificates.
- No shell, no 32-bit programs, no display and no sound. Programs can make
  windows, get their messages and draw into bitmaps; nothing is shown.

Its entrypoint is `wine`:

```console
$ docker load -i wine-image.tar.gz
$ docker run --rm wine-image cmd /c ver
$ docker run --rm -v "$PWD:/work" wine-image 'Z:\work\program.exe'
```

## Building

With a Docker that runs arm64 images, and Go for the test program:

```console
$ make
```

`image/` has the Dockerfile and a script for each step: Debian's libraries and
Hangover's Wine (`packages.sh`), the root file system (`rootfs.sh`), the Wine
prefix (`prefix.sh`), the licenses (`licenses.sh`), and for a release the
source of all of it (`sources.sh`). `probe/` is the Windows program that tests
the image.

## Releases

A tag `v*` runs `.github/workflows/release.yml`, which builds the image from
the tag's source on GitHub's runner and releases `wine-image.tar.gz`, the
image, and `sources.tar`, the source of the software in it. Both have a build
provenance attestation: GitHub's signed statement of the repository, the
workflow and the commit a file was built from. To verify one:

```console
$ gh attestation verify wine-image.tar.gz \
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

## License

What is written here is under the [MIT license](LICENSE). The image is other
projects' software under their licenses: see [THIRD-PARTY.md](THIRD-PARTY.md).
