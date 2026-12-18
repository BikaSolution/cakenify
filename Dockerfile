# Base images are pinned by tag AND digest so a re-pushed tag can't silently
# change what we build on. Dependabot (.github/dependabot.yml) bumps both.
FROM golang:1.27.5-alpine3.24@sha256:73ccbb50bd7aee45389a12248d61e76f144a841429551fd6208201b535b09868 AS build
WORKDIR /src

ENV CGO_ENABLED=0 \
    GOOS=linux \
    GOFLAGS=-mod=readonly \
    GOTOOLCHAIN=local

COPY go.mod go.sum ./
RUN go mod download && go mod verify

# Copy only what the build needs (never `COPY . .`), so nothing stray in the
# build context — .env files, pgdata/, secrets — can end up in a layer.
# Templates and static assets are embedded via web/embed.go.
COPY cmd ./cmd
COPY internal ./internal
COPY pkg ./pkg
COPY web ./web
RUN go build -trimpath -buildvcs=false -ldflags="-s -w -buildid=" -o /out/cakenify ./cmd/cakenify

# distroless/static: no shell, no package manager, no libc utilities — just
# CA certs and the (statically-linked, CGO_ENABLED=0) binary. The IANA tz
# database is embedded in the binary itself (time/tzdata import in main.go),
# so nothing else is needed for CAKENIFY_TIMEZONE to work.
# :nonroot runs as uid/gid 65532, never root.
FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=build /out/cakenify /usr/local/bin/cakenify
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/cakenify"]
