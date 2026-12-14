# syntax=docker/dockerfile:1

# fake-signals, the in-memory turf.Signals endpoint of the watcher library, and
# fake-aws, for hack/e2e.sh only: one image with both. It is never published.
FROM --platform=$BUILDPLATFORM golang:1.27.5@sha256:69a66737734b5ce5a8fd0d5f4a6f2cfa052d4c5771d9617947b0603680551deb AS build
ARG TARGETOS
ARG TARGETARCH
# TEMPORARY, as in the Dockerfile.
COPY --from=library . /turf-watcher-go
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY watcher ./watcher
RUN CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH \
    go build -trimpath -o /out/ ./cmd/fake-aws github.com/turfbuild/turf-watcher-go/cmd/fake-signals

FROM gcr.io/distroless/static-debian12:nonroot@sha256:afa5c872c891853ca7fcf1f12c3edb23f7eeef36189728842dd51042ff57f7ab
LABEL org.opencontainers.image.title="turf-watcher-aws-fakes" \
      org.opencontainers.image.description="Test doubles of the Turf engine's turf.Signals endpoint and of CloudTrail and STS, for tests" \
      org.opencontainers.image.source="https://github.com/turfbuild/turf-watcher-aws" \
      org.opencontainers.image.licenses="Apache-2.0"
COPY --from=build /out/fake-aws /out/fake-signals /
USER 65532:65532
