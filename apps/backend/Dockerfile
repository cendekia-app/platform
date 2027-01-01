# syntax=docker/dockerfile:1.7
# One image for every deploy unit; each command in cmd/ is a binary in /:
#   docker run cendekia-backend                      the api service
#   docker run --entrypoint /worker cendekia-backend the worker service
#   docker run --entrypoint /job cendekia-backend backup
# Build from the repository root, where go.mod lives:
#   docker build -f apps/backend/Dockerfile .

FROM postgres:19-alpine@sha256:6b82e2d3451fb17269ec8993e3aaad8e02f8d729c8c207a0a3cb83a3e938b6b8 AS clients
# Resolve symlinks in the source stage. Include the interpreter and transitive dependencies for this architecture.
# /bin and /lib of the final image are links into /usr, and COPY cannot replace a link with a directory.
SHELL ["/bin/ash", "-eo", "pipefail", "-c"]
RUN set -eu; mkdir -p /clients/usr/local/bin; \
    cp /usr/local/bin/pg_dump /usr/local/bin/pg_restore /clients/usr/local/bin/; \
    for binary in /clients/usr/local/bin/*; do ldd "$binary"; done | awk '/=>/ {print $3} /^[[:space:]]*\/lib\/ld-musl/ {print $1}' | sort -u | \
    while read -r lib; do copy="/clients/usr${lib#/usr}"; mkdir -p "$(dirname "$copy")"; cp -L "$lib" "$copy"; done
# The official Alpine image builds PostgreSQL from source. Everything
# outside /usr/local must be owned by a package in the pinned APK database.
RUN set -eu; mkdir -p /clients/usr/share/cendekia; \
    inventory=/clients/usr/share/cendekia/postgres-clients.tsv; \
    for copy in /clients/usr/local/bin/* /clients/usr/lib/* /clients/usr/local/lib/*; do \
        path="${copy#/clients}"; source="$path"; \
        case "$path" in \
            /usr/local/bin/*|/usr/local/lib/libpq.so.*) pkg=postgresql; version="$PG_VERSION" ;; \
            *) test -e "$source" || source="${path#/usr}"; \
               owner="$(apk info -W "$(readlink -f "$source")" | awk '{print $NF}')"; \
               pkg="$(echo "$owner" | sed -E 's/-[0-9][^-]*-r[0-9]+$//')"; version="${owner#"$pkg"-}"; \
               test -n "$pkg" && test "$pkg" != "$owner" || exit 1 ;; \
        esac; \
        cmp "$source" "$copy"; \
        printf '%s\t%s\t%s\t%s\n' "$path" "$pkg" "$version" "$(sha256sum "$copy" | awk '{print $1}')" >> "$inventory"; \
    done; \
    test "$(wc -l < "$inventory")" -eq "$(find /clients -type f ! -name postgres-clients.tsv | wc -l)"

FROM golang:1.27.5-alpine@sha256:8a75a689dd0c842764e6df05ff6d8a06fd2c2824f3668352f747bef28e6b39fa AS build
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
