# syntax=docker/dockerfile:1.7
# One image for every deploy unit; each command in cmd/ is a binary in /:
#   docker run cendekia-backend                      the api service
#   docker run --entrypoint /worker cendekia-backend the worker service
#   docker run --entrypoint /job cendekia-backend backup
# Build from the repository root, where go.mod lives:
#   docker build -f apps/backend/Dockerfile .

FROM postgres:18-alpine@sha256:5a7b763f3942d5a6fb42d1d966db8b86de69dfb6ebe7a95670231bc110622a9d AS clients
# Resolve symlinks in the source stage. Include the interpreter and transitive dependencies for this architecture.
SHELL ["/bin/ash", "-eo", "pipefail", "-c"]
RUN set -eu; mkdir -p /clients/bin; \
    cp /usr/local/bin/pg_dump /usr/local/bin/pg_restore /clients/bin/; \
    for binary in /clients/bin/*; do ldd "$binary"; done | awk '/=>/ {print $3} /^[[:space:]]*\/lib\/ld-musl/ {print $1}' | sort -u | \
    while read -r lib; do mkdir -p "/clients$(dirname "$lib")"; cp -L "$lib" "/clients$lib"; done

FROM golang:1.27.5-alpine@sha256:116c17d8c68fa18fe4d06e6701246279c4640780f2b45d91282fa33b3bc8e3b1 AS build
WORKDIR /src
ENV CGO_ENABLED=0 GOFLAGS=-trimpath
COPY go.mod go.sum ./
# No `go mod download`: the module also lists the repo tools (sqlc, vacuum, govulncheck); go build fetches only what the commands import.
COPY apps/backend ./apps/backend
ARG COMMIT=unknown
RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
    go build -ldflags="-s -w -X github.com/cendekia-app/platform/apps/backend/kernel/app.commit=${COMMIT}" -o /out/ ./apps/backend/cmd/...

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=clients /clients/ /
COPY --from=build /out/ /
# 65532 is the nonroot user of distroless images; numeric so the runtime never has to resolve a name.
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/api"]
