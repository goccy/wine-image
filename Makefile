# Builds, tests and packs the image of one architecture, ARCH: arm64 or amd64.
# Needs a Docker that runs images of it, Go and zstd.

ARCH   ?= arm64
DOCKER ?= docker
OUT    := out
IMAGE  := wine-image-$(ARCH)
EROFS  := wine-$(ARCH).erofs
BUILD  := $(DOCKER) build --platform linux/$(ARCH)
RUN    := $(DOCKER) run --rm --platform linux/$(ARCH)

# What the image of ARCH runs: Windows programs for these architectures.
PROBES_arm64 := arm64 amd64
PROBES_amd64 := amd64

.PHONY: all image test release sources notes

all: image test release

## image: build the image.
image:
	$(BUILD) --target image -t $(IMAGE) image

## test: test the compressor, and run the Windows program probe in the image,
## built for each architecture whose programs the image runs.
test: $(PROBES_$(ARCH):%=test-%)
	go test ./cmd/seekable

test-%:
	mkdir -p $(OUT)/probes
	GOOS=windows GOARCH=$* go build -o $(OUT)/probes/$*.exe ./cmd/probe
	$(RUN) -v "$(CURDIR)/$(OUT)/probes:/probes:ro" $(IMAGE) 'Z:\probes\$*.exe'

## release: the image as a compressed file system in one file, compared with
## the files it is of as the Docker host's kernel reads it.
release:
	mkdir -p $(OUT)/release
	$(BUILD) --target erofs -t $(IMAGE)-erofs image
	$(RUN) --privileged $(IMAGE)-erofs sh -c \
		'mount -t erofs -o ro,loop /build/wine.erofs /mnt && diff -r --no-dereference /rootfs /mnt'
	$(RUN) $(IMAGE)-erofs cat /build/wine.erofs > $(OUT)/$(EROFS)
	go run ./cmd/seekable $(OUT)/$(EROFS) $(OUT)/release/$(EROFS).zst
	zstd -q -d -c $(OUT)/release/$(EROFS).zst | cmp - $(OUT)/$(EROFS)

## sources: the source of the software in the image, as one file.
sources:
	mkdir -p $(OUT)/release
	$(BUILD) --target sources -t $(IMAGE)-sources image
	$(RUN) $(IMAGE)-sources tar -cf - -C / sources > $(OUT)/release/sources-$(ARCH).tar

## notes: what the release is made of, for its notes.
notes:
	@echo '`wine-arm64.erofs.zst` and `wine-amd64.erofs.zst` are the images, `sources-arm64.tar`'
	@echo 'and `sources-amd64.tar` the source of the software in them.'
	@echo
	@echo "- Hangover (arm64): \`$$(grep '^hangover=' image/packages.sh)\`, \`$$(grep '^hangover_sha256=' image/packages.sh)\`"
	@echo "- WineHQ (amd64): \`$$(grep '^winehq=' image/packages.sh)\`, \`$$(grep '^winehq_sha256=' image/packages.sh)\`, \`$$(grep '^winehq_amd64_sha256=' image/packages.sh)\`"
	@echo "- Debian: \`$$(grep '^snapshot=' image/packages.sh)\`"
	@echo "- \`$$(zstd --version)\`"
