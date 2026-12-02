# syntax=docker/dockerfile:1
# Developer toolchain: Go + code generators + linters. Used only via `docker compose run --rm tools`.

ARG GO_IMAGE=golang:1.27.4-alpine

FROM ${GO_IMAGE} AS builder
ARG BUF_VERSION=v1.75.0
ARG PROTOC_GEN_GO_VERSION=v1.36.12
ARG SQLC_VERSION=v1.31.1
ARG GOLANGCI_LINT_VERSION=v2.15.0
ARG GOOSE_VERSION=v3.30.2
# sqlc's PostgreSQL parser (pg_query_go) needs cgo.
RUN apk add --no-cache build-base git
ENV GOBIN=/out
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go install -trimpath -ldflags="-s -w" github.com/bufbuild/buf/cmd/buf@${BUF_VERSION} && \
    CGO_ENABLED=0 go install -trimpath -ldflags="-s -w" google.golang.org/protobuf/cmd/protoc-gen-go@${PROTOC_GEN_GO_VERSION} && \
    CGO_ENABLED=0 go install -trimpath -ldflags="-s -w" github.com/golangci/golangci-lint/v2/cmd/golangci-lint@${GOLANGCI_LINT_VERSION} && \
    CGO_ENABLED=0 go install -trimpath -ldflags="-s -w" \
      -tags='no_clickhouse no_libsql no_mssql no_mysql no_sqlite3 no_vertica no_ydb' \
      github.com/pressly/goose/v3/cmd/goose@${GOOSE_VERSION} && \
    CGO_ENABLED=1 go install -trimpath -ldflags="-s -w" github.com/sqlc-dev/sqlc/cmd/sqlc@${SQLC_VERSION}

FROM ${GO_IMAGE}
# git: go modules; make: convenience; build-base: `go test -race` needs cgo.
RUN apk add --no-cache git make build-base
COPY --from=builder /out/ /usr/local/bin/
ENV CGO_ENABLED=0 \
    GOFLAGS=-buildvcs=false \
    GOLANGCI_LINT_CACHE=/root/.cache/golangci-lint
WORKDIR /src/servers
