# auth-service image: make build-image (build context — repo ildizi).
# 1) web: React SPA build (api/internal/web/dist), Go binary ichiga embed qilinadi
# 2) build: rasmiy golang image'da statik binary (CGO o'chiq)
# 3) runtime: distroless static, nonroot user — faqat binary va runtime fayllar

FROM node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.26 AS build
WORKDIR /src/api
COPY api/go.mod api/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY api/cmd/ cmd/
COPY api/internal/ internal/
COPY --from=web /src/api/internal/web/dist internal/web/dist
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/auth-service ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/auth-service ./auth-service
COPY api/migrations/ api/migrations/
COPY docs/api/openapi.json docs/api/openapi.json
COPY config/config.yaml config/config.yaml
# JWT kaliti image'ga kirmaydi:
# JWT_PRIVATE_KEY_PATH bo'yicha volume/secret sifatida ulanadi (standart certs/private.pem).
EXPOSE 5000
USER nonroot:nonroot
ENTRYPOINT ["/app/auth-service"]
