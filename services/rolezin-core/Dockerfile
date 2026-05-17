# ---- base toolchain ----
FROM golang:1.23-alpine AS base
WORKDIR /app
RUN apk add --no-cache git build-base ca-certificates

# ---- deps ----
FROM base AS deps
COPY go.mod go.sum* ./
RUN go mod download || true

# ---- dev (compose target) ----
# Vamos rodar com `go run ./cmd/core` montando o volume; útil pra ciclo de dev.
FROM base AS dev
RUN go install github.com/cosmtrek/air@latest || true
COPY --from=deps /go/pkg /go/pkg
COPY . .
EXPOSE 8080
CMD ["go", "run", "./cmd/core"]

# ---- build (binário estático) ----
FROM base AS build
COPY --from=deps /go/pkg /go/pkg
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/core ./cmd/core

# ---- runtime (distroless) ----
FROM gcr.io/distroless/static-debian12:nonroot AS runtime
WORKDIR /app
COPY --from=build /out/core /app/core
USER nonroot:nonroot
EXPOSE 8080
ENTRYPOINT ["/app/core"]
