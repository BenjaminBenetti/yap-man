# The dictation server: one static binary and nothing else.
# Build from the repo root: docker build -f deploy/server/Dockerfile .
# It is built on the processor at hand, also for other ones.
FROM --platform=$BUILDPLATFORM golang:1.27 AS build
WORKDIR /src
COPY go.mod ./
COPY cmd cmd
COPY internal internal
ARG TARGETARCH VERSION=dev
RUN CGO_ENABLED=0 GOARCH=$TARGETARCH go build -trimpath -o /yap-server \
    -ldflags "-s -w -X github.com/BenjaminBenetti/yap-man/internal/version.Version=$VERSION" \
    ./cmd/yap-server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /yap-server /yap-server
EXPOSE 8091
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s CMD ["/yap-server", "health"]
ENTRYPOINT ["/yap-server"]
