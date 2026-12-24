# Makes the module github.com/goccy/go-wine-bundle, in bundle/: its code is
# there, and wine.img, the image it embeds, is built from image/. Needs a
# Docker that runs arm64 images, Go and zstd.

DOCKER ?= docker
OUT    := out
IMAGE  := wine-image

.PHONY: all image probe pack test sources release notes

all: image probe pack test

## image: build the image, and save it for pack.
image:
	mkdir -p $(OUT)
	$(DOCKER) build --target image -t $(IMAGE) image
	$(DOCKER) save -o $(OUT)/wine.tar $(IMAGE)

## probe: run the Windows program bundle/internal/probe in the image, on the
## kernel of the Docker host.
probe:
	mkdir -p $(OUT)/probes
	cd bundle && GOOS=windows GOARCH=arm64 go build -o ../$(OUT)/probes/arm64.exe ./internal/probe
	cd bundle && GOOS=windows GOARCH=amd64 go build -o ../$(OUT)/probes/amd64.exe ./internal/probe
	$(DOCKER) run --rm -v "$(CURDIR)/$(OUT)/probes:/probes:ro" $(IMAGE) 'Z:\probes\arm64.exe'
	$(DOCKER) run --rm -v "$(CURDIR)/$(OUT)/probes:/probes:ro" $(IMAGE) 'Z:\probes\amd64.exe'

## pack: make the file the module embeds of the saved image.
pack:
	mkdir -p $(OUT)/work
	cd bundle && go run ./internal/pack ../$(OUT)/wine.tar wine.img ../$(OUT)/work
	ls -l bundle/wine.img

## test: test the module, which runs the probe with go-linux.
test:
	cd bundle && go vet ./... && go test -count=1 -v ./...

## sources: the source of the software in the image, as one file.
sources:
	mkdir -p $(OUT)/release
	$(DOCKER) build --target sources -t $(IMAGE)-sources image
	$(DOCKER) run --rm $(IMAGE)-sources tar -cf - -C / sources > $(OUT)/release/sources.tar

## release: the module as one file, and the sha256 manifest of its files,
## which is also what release.yml attests.
release:
	mkdir -p $(OUT)/release
	{ git -C bundle ls-files; echo wine.img; } | LC_ALL=C sort > $(OUT)/files.txt
	tar -czf $(OUT)/release/go-wine-bundle.tar.gz -C bundle -T $(OUT)/files.txt
	cd bundle && xargs shasum -a 256 < ../$(OUT)/files.txt > ../$(OUT)/release/go-wine-bundle.sha256

## notes: what the release is made of, for its notes.
notes:
	@echo '`go-wine-bundle.tar.gz` is the module github.com/goccy/go-wine-bundle, `go-wine-bundle.sha256` has the hashes of its files, and `sources.tar` is the source of the software in `wine.img`.'
	@echo
	@echo "- wine.img: sha256 \`$$(shasum -a 256 bundle/wine.img | cut -d ' ' -f 1)\`"
	@echo "- Hangover: \`$$(grep '^hangover=' image/packages.sh)\`, \`$$(grep '^hangover_sha256=' image/packages.sh)\`"
	@echo "- Debian: \`$$(grep '^snapshot=' image/packages.sh)\`"
	@echo "- \`$$(zstd --version)\`"
	@echo "- \`$$(go version)\`"
