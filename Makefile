# Builds and tests the image. Needs a Docker that runs arm64 images, and Go for
# the test program.

DOCKER ?= docker
OUT    := out
IMAGE  := wine-image

.PHONY: all image test release sources notes

all: image test

## image: build the image.
image:
	$(DOCKER) build --target image -t $(IMAGE) image

## test: run the Windows program probe in the image, built for arm64 and x64.
test:
	mkdir -p $(OUT)/probes
	GOOS=windows GOARCH=arm64 go build -o $(OUT)/probes/arm64.exe ./probe
	GOOS=windows GOARCH=amd64 go build -o $(OUT)/probes/amd64.exe ./probe
	$(DOCKER) run --rm -v "$(CURDIR)/$(OUT)/probes:/probes:ro" $(IMAGE) 'Z:\probes\arm64.exe'
	$(DOCKER) run --rm -v "$(CURDIR)/$(OUT)/probes:/probes:ro" $(IMAGE) 'Z:\probes\amd64.exe'

## release: the image as one file, as docker load reads it.
release:
	mkdir -p $(OUT)/release
	$(DOCKER) save -o $(OUT)/image.tar $(IMAGE)
	gzip -9 -c $(OUT)/image.tar > $(OUT)/release/wine-image.tar.gz

## sources: the source of the software in the image, as one file.
sources:
	mkdir -p $(OUT)/release
	$(DOCKER) build --target sources -t $(IMAGE)-sources image
	$(DOCKER) run --rm $(IMAGE)-sources tar -cf - -C / sources > $(OUT)/release/sources.tar

## notes: what the release is made of, for its notes.
notes:
	@echo '`wine-image.tar.gz` is the image, for `docker load`, and `sources.tar` the source of the software in it.'
	@echo
	@echo "- Hangover: \`$$(grep '^hangover=' image/packages.sh)\`, \`$$(grep '^hangover_sha256=' image/packages.sh)\`"
	@echo "- Debian: \`$$(grep '^snapshot=' image/packages.sh)\`"
