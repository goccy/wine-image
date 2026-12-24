# wine-image

Builds the Go module
[go-wine-bundle](https://github.com/goccy/go-wine-bundle): Wine, with FEX for
x64 programs, in a Linux image that a Go program embeds and runs with
[go-linux](https://github.com/goccy/go-linux). To use it, see go-wine-bundle.

- `image/` builds the image with Docker, a script a step: Debian's libraries
  and Hangover's Wine (`packages.sh`), the root file system (`rootfs.sh`), the
  Wine prefix (`prefix.sh`), the licenses (`licenses.sh`), and for a release
  the source of all of it (`sources.sh`).
- `bundle/` is the module: its code, the command that packs the image into
  `wine.img` (`internal/pack`), and the Windows program that tests it
  (`internal/probe`).

## Building

With a Docker that runs arm64 images, Go and zstd:

```console
$ make
```

It builds the image, runs the test program in it with Docker, packs it as
`bundle/wine.img`, and runs the test program with go-linux.

## Releases

A tag `v*` runs `.github/workflows/release.yml`, which builds everything from
the tag's source on GitHub's runner and makes a release of

- `go-wine-bundle.tar.gz`, the module,
- `go-wine-bundle.sha256`, the hashes of the files in it,
- `sources.tar`, the source of the software in the image.

Each file of the module, and both archives, have a build provenance
attestation: GitHub's signed statement of the repository, the workflow and the
commit they were built from. To verify one:

```console
$ gh attestation verify go-wine-bundle.tar.gz \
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
projects' software under their licenses: see
[bundle/THIRD-PARTY.md](bundle/THIRD-PARTY.md).
