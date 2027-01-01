# =============================================================================
# Ortus - Default Dockerfile (Alpine-based)
# Supports: linux/amd64, linux/arm64
#
# Alternative Dockerfiles:
#   - Dockerfile.alpine  (same as this, explicit Alpine)
#   - Dockerfile.ubuntu  (Ubuntu-based variant)
# =============================================================================

# Build arguments for version info
ARG VERSION=dev
ARG COMMIT=none
ARG BUILD_DATE=unknown

# =============================================================================
# Build stage - dev image includes Go 1.24.4 and all build tools
# =============================================================================
FROM ghcr.io/jobrunner/spatialite-base-image:alpine-dev-3.0.52@sha256:49963410772711bebae4d09a8401212cea387c185772ee2a3ead5884defd8fe7 AS builder

# Re-declare ARGs after FROM
ARG VERSION
ARG COMMIT
ARG BUILD_DATE

# hadolint ignore=DL3002
USER root

WORKDIR /build

# Copy go module files first (better layer caching).
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build with CGO enabled
# Use ARG values if provided, otherwise fall back to git
RUN CGO_ENABLED=1 go build \
    -ldflags="-s -w -X main.version=${VERSION:-$(git describe --tags --always --dirty 2>/dev/null || echo dev)} \
              -X main.commit=${COMMIT:-$(git rev-parse --short HEAD 2>/dev/null || echo none)} \
              -X main.buildDate=${BUILD_DATE:-$(date -u +%Y-%m-%dT%H:%M:%SZ)}" \
    -o ortus ./cmd/ortus

# =============================================================================
# Runtime stage - minimal runtime image (SAME VERSION!)
# =============================================================================
FROM ghcr.io/jobrunner/spatialite-base-image:alpine-3.0.52@sha256:58a0ce498f8fb5688fb2961065fccd6443386a54b86951ed5eed23333562a403

USER root

# Since base image 2.0.0 the runtime ships only the SpatiaLite stack (no
# GDAL/Python — spatialite-base-image#6), and a monthly rebuild republishes
# the tags with fresh Alpine patches. CVE fixes arrive via base-image bumps
# (Dependabot) and the monthly rebuild, guarded by the CI Trivy gate and the
# weekly published-image scan.
# Since 3.0.0 PROJ and libspatialite are self-built without libcurl (PROJ CDN
# grid downloads are unavailable) and live under /usr/local/lib — see
# SPATIALITE_LIBRARY_PATH below.

# Create non-root user with a FIXED uid/gid. Without -u/-g the tool takes the
# next free system id, which moves whenever the base image adds a system user
# (klogd=100 made ortus 100 -> 101) — and mounted volumes written by the old id
# (the 0700 raster extraction cache) become unreadable. 10100 is outside the
# system ranges and distinct from the base image's spatialite user (10001); if a
# base image ever claims it, the build fails instead of drifting silently.
# scripts/smoke-image.sh checks the id of every built image.
RUN addgroup -S -g 10100 ortus && adduser -S -u 10100 -G ortus ortus

# Create directories
RUN mkdir -p /app/data /app/cache && \
    chown -R ortus:ortus /app

WORKDIR /app

# Copy only the binary from builder
COPY --from=builder /build/ortus /app/ortus

# Set ownership
RUN chown -R ortus:ortus /app

USER ortus

# Set SpatiaLite library path for the runtime (self-built since base image
# 3.0.0, installed under /usr/local/lib)
ENV SPATIALITE_LIBRARY_PATH=/usr/local/lib/mod_spatialite.so

# Server configuration via environment variables
# Override at runtime: docker run -e ORTUS_SERVER_PORT=9090 ortus
ENV ORTUS_SERVER_HOST=0.0.0.0
ENV ORTUS_SERVER_PORT=8080
ENV ORTUS_STORAGE_TYPE=local
ENV ORTUS_STORAGE_LOCAL_PATH=/app/data
ENV ORTUS_LOGGING_LEVEL=info
ENV ORTUS_LOGGING_FORMAT=json

# Expose ports
EXPOSE 8080 443

# Health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD ["wget", "--no-verbose", "--tries=1", "--spider", "http://localhost:8080/health/live"]

# Start server
# Configure via ENV: docker run -e ORTUS_SERVER_PORT=9090 -e ORTUS_LOGGING_LEVEL=debug ortus
# Or via CLI args:   docker run ortus --port 9090 --log-level debug
ENTRYPOINT ["/app/ortus"]
CMD []
