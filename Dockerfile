# syntax=docker/dockerfile:1

# ---- build ----
FROM golang:1.27-alpine AS build
WORKDIR /src
COPY . .
ARG CMD=./cmd/vigia
# `go build` fetches only the modules the binary imports; a plain
# `go mod download` would also pull the goose/sqlc tool dependencies.
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/vigia ${CMD}

# ---- runtime ----
FROM gcr.io/distroless/static:nonroot
COPY --from=build /out/vigia /vigia
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/vigia"]
