# syntax=docker/dockerfile:1
# Build context: repository root (needs servers/ and data/).

FROM golang:1.27.4-alpine AS build
WORKDIR /src
COPY servers/go.mod servers/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY servers/ ./
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -buildvcs=false -ldflags="-s -w" -o /out/gameserver ./cmd/gameserver

FROM gcr.io/distroless/static-debian13:nonroot
COPY --from=build /out/gameserver /gameserver
COPY data/ /data/
USER nonroot:nonroot
EXPOSE 7777
ENTRYPOINT ["/gameserver"]
CMD ["serve"]
