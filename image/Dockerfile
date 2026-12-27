# The Wine image: Wine for 64-bit Windows programs in a Linux root file system,
# with a prefix that is ready to use. The arm64 image runs programs for arm64,
# and for x64 through FEX; the amd64 image runs programs for x64.

# debian:trixie-slim of 2026-12-18.
FROM debian@sha256:faa19aad47c2bab02ff384beff2e98af8a452d6a089015a639b502e123d48979 AS build

COPY packages.sh /build/
RUN bash /build/packages.sh

COPY rootfs.sh /build/
RUN bash /build/rootfs.sh

COPY prefix.sh /build/
RUN bash /build/prefix.sh

COPY licenses.sh fex-submodules.txt /build/
RUN bash /build/licenses.sh

FROM scratch AS image
COPY --from=build /rootfs /
USER user
ENV PATH=/usr/bin HOME=/home/user LANG=C.UTF-8 WINEPREFIX=/wine WINEDEBUG=-all
WORKDIR /wine/drive_c
ENTRYPOINT ["/usr/bin/wine"]

# The image as a file system in a file, for its release.
FROM build AS erofs
COPY erofs.sh /build/
RUN bash /build/erofs.sh

# The source of what is in the image, for its release.
FROM build AS sources
COPY sources.sh /build/
RUN bash /build/sources.sh
