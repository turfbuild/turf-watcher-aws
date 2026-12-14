# syntax=docker/dockerfile:1

# The build stage runs on the build host's platform and cross-compiles, so a
# multi-platform build needs no emulation. The Go version is go.mod's
# toolchain line.
FROM --platform=$BUILDPLATFORM golang:1.27.5@sha256:69a66737734b5ce5a8fd0d5f4a6f2cfa052d4c5771d9617947b0603680551deb AS build
ARG TARGETOS
ARG TARGETARCH
ARG VERSION=dev
# TEMPORARY, until the library is published: go.mod replaces it with ../turf-watcher-go.
COPY --from=library . /turf-watcher-go
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY watcher ./watcher
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -ldflags "-s -w -X main.version=${VERSION}" \
      -o /out/turf-watcher-aws ./cmd/turf-watcher-aws

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
ARG VERSION=dev
LABEL org.opencontainers.image.title="turf-watcher-aws" \
      org.opencontainers.image.description="Turf watcher for AWS: reads CloudTrail event history for the objects that drift sources name and posts their changes to the Turf engine" \
      org.opencontainers.image.source="https://github.com/turfbuild/turf-watcher-aws" \
      org.opencontainers.image.licenses="Apache-2.0" \
      org.opencontainers.image.version="${VERSION}"
COPY --from=build /out/turf-watcher-aws /turf-watcher-aws
USER 65532:65532
ENTRYPOINT ["/turf-watcher-aws"]
