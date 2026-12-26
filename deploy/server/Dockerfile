# The dictation server: one static binary and nothing else.
# Build from the repo root: docker build -f deploy/server/Dockerfile .
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod ./
COPY cmd cmd
COPY internal internal
RUN CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o /yap-server ./cmd/yap-server

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /yap-server /yap-server
EXPOSE 8091
HEALTHCHECK --interval=30s --timeout=5s --start-period=5s CMD ["/yap-server", "health"]
ENTRYPOINT ["/yap-server"]
