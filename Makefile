# Builds, tests and packs the image. Needs a Docker that runs arm64 images, Go
# and zstd.

DOCKER ?= docker
OUT    := out
IMAGE  := wine-image

.PHONY: all image test release sources notes

all: image test release

## image: build the image.
image:
	$(DOCKER) build --target image -t $(IMAGE) image

## test: test the compressor, and run the Windows program probe in the image,
## built for arm64 and x64.
test:
	go test ./cmd/seekable
	mkdir -p $(OUT)/probes
	GOOS=windows GOARCH=arm64 go build -o $(OUT)/probes/arm64.exe ./cmd/probe
	GOOS=windows GOARCH=amd64 go build -o $(OUT)/probes/amd64.exe ./cmd/probe
	$(DOCKER) run --rm -v "$(CURDIR)/$(OUT)/probes:/probes:ro" $(IMAGE) 'Z:\probes\arm64.exe'
	$(DOCKER) run --rm -v "$(CURDIR)/$(OUT)/probes:/probes:ro" $(IMAGE) 'Z:\probes\amd64.exe'

## release: the image as a compressed file system in one file, compared with
## the files it is of as the Docker host's kernel reads it.
release:
	mkdir -p $(OUT)/release
	$(DOCKER) build --target erofs -t $(IMAGE)-erofs image
	$(DOCKER) run --rm --privileged $(IMAGE)-erofs sh -c \
		'mount -t erofs -o ro,loop /build/wine.erofs /mnt && diff -r --no-dereference /rootfs /mnt'
	$(DOCKER) run --rm $(IMAGE)-erofs cat /build/wine.erofs > $(OUT)/wine.erofs
	go run ./cmd/seekable $(OUT)/wine.erofs $(OUT)/release/wine.erofs.zst
	zstd -q -d -c $(OUT)/release/wine.erofs.zst | cmp - $(OUT)/wine.erofs

## sources: the source of the software in the image, as one file.
sources:
	mkdir -p $(OUT)/release
	$(DOCKER) build --target sources -t $(IMAGE)-sources image
	$(DOCKER) run --rm $(IMAGE)-sources tar -cf - -C / sources > $(OUT)/release/sources.tar

## notes: what the release is made of, for its notes.
notes:
	@echo '`wine.erofs.zst` is the image, `sources.tar` the source of the software in it.'
	@echo
	@echo "- Hangover: \`$$(grep '^hangover=' image/packages.sh)\`, \`$$(grep '^hangover_sha256=' image/packages.sh)\`"
	@echo "- Debian: \`$$(grep '^snapshot=' image/packages.sh)\`"
	@echo "- \`$$(zstd --version)\`"
