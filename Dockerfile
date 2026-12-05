# syntax=docker/dockerfile:1.7

FROM node:25-alpine AS web-build

WORKDIR /src
COPY web/package*.json ./web/
RUN --mount=type=cache,target=/root/.npm \
    npm --prefix web ci

COPY web ./web
RUN npm --prefix web run build

FROM golang:1.27.4-bookworm AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    PLAYWRIGHT_DRIVER_PATH=/out/playwright-driver PLAYWRIGHT_BROWSERS_PATH=/out/playwright-browsers \
    go run github.com/mxschmitt/playwright-go/cmd/playwright install --only-shell chromium
RUN chmod -R a-w,go-rwx /out/playwright-driver /out/playwright-browsers
COPY cmd ./cmd
COPY internal ./internal
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -o /out/site ./cmd/server

FROM debian:bookworm-slim AS production

# Playwright's Chromium libraries for Debian 12, with fonts for headless rendering.
RUN apt-get update \
    && apt-get install -y --no-install-recommends \
       ca-certificates fonts-liberation \
       libasound2 libatk-bridge2.0-0 libatk1.0-0 libatspi2.0-0 libcairo2 \
       libcups2 libdbus-1-3 libdrm2 libgbm1 libglib2.0-0 libnspr4 libnss3 \
       libpango-1.0-0 libx11-6 libxcb1 libxcomposite1 libxdamage1 libxext6 \
       libxfixes3 libxkbcommon0 libxrandr2 \
    && rm -rf /var/lib/apt/lists/* \
    && addgroup --system --gid 10001 site \
    && adduser --system --uid 10001 --gid 10001 --home /home/site site \
    && mkdir -p /home/site/.cache \
    && chown -R site:site /home/site

WORKDIR /app
COPY --from=build --chown=10001:10001 --chmod=0500 /out/site ./site
COPY --from=web-build /src/web/out ./web/out
COPY --from=build --chown=10001:10001 /out/playwright-driver /opt/playwright-driver
COPY --from=build --chown=10001:10001 /out/playwright-browsers /opt/playwright-browsers

ENV PORT=8080 STATIC_DIR=./web/out \
    PLAYWRIGHT_DRIVER_PATH=/opt/playwright-driver \
    PLAYWRIGHT_BROWSERS_PATH=/opt/playwright-browsers
USER 10001:10001
RUN /opt/playwright-driver/node /opt/playwright-driver/package/cli.js --version
EXPOSE 8080

ENTRYPOINT ["./site"]
