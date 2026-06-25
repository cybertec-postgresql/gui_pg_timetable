# Multi-stage build for pg_timetable Studio: build the React UI, embed it into a
# static Go binary, ship on distroless. Result is one small, shell-less image.

# 1) Build the frontend (Vite) → dist
FROM node:22-alpine AS frontend
WORKDIR /app/frontend
COPY frontend/package.json frontend/package-lock.json* ./
RUN npm ci || npm install
COPY frontend/ ./
# Override the dev outDir (../backend/...) and emit into this stage's dist.
RUN npx vite build --outDir dist --emptyOutDir

# 2) Build the Go binary with the UI embedded (CGO-free static)
FROM golang:1.26-alpine AS backend
ARG VERSION=dev
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
COPY --from=frontend /app/frontend/dist ./internal/web/dist
RUN CGO_ENABLED=0 go build -trimpath \
    -ldflags "-s -w -X github.com/cybertec-postgresql/pg_timetable-studio/internal/api.Version=${VERSION}" \
    -o /pgtt_gui ./cmd/server

# 3) Minimal runtime
FROM gcr.io/distroless/static-debian12:nonroot
LABEL org.opencontainers.image.title="pg_timetable Studio" \
      org.opencontainers.image.description="Open-source web GUI for pg_timetable — the advanced PostgreSQL job scheduler by CYBERTEC." \
      org.opencontainers.image.source="https://github.com/cybertec-postgresql/gui_pg_timetable" \
      org.opencontainers.image.licenses="PostgreSQL" \
      org.opencontainers.image.vendor="CYBERTEC PostgreSQL International GmbH"
WORKDIR /
COPY --from=backend /pgtt_gui /pgtt_gui
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/pgtt_gui"]
