# Run with Docker

## docker run

```bash
docker run -d \
  -p 8080:8080 \
  -v /path/to/geopackages:/data \
  -e ORTUS_STORAGE_LOCAL_PATH=/data \
  ghcr.io/jobrunner/ortus:latest
```

## docker compose

```yaml
services:
  ortus:
    image: ghcr.io/jobrunner/ortus:latest
    ports:
      - "8080:8080"
      - "9090:9090"  # metrics
    volumes:
      # Must be writable: ortus builds R-tree indexes inside the GeoPackages on
      # first load, and SQLite writes a journal alongside the DB. Not read-only.
      - ./data:/data
    environment:
      ORTUS_STORAGE_LOCAL_PATH: /data
      ORTUS_LOGGING_LEVEL: info
      ORTUS_SERVER_CORS_ALLOWED_ORIGINS: "https://example.com,https://*.myapp.com"
```

## Volume ownership

The image runs as user `ortus` with the fixed uid/gid **10100:10100** (since
3.0.0; earlier images took whatever system id was free —
100:101 up to 2.2.x, 101:102 in 2.3.x). Every writable mount must belong to it,
above all the raster extraction cache (`raster.extract_cache_dir`): its
`<id>@<fingerprint>` dirs are created `0700`, so a cache written under another
id can't be read and every raster source fails to load. When upgrading from an
older image, change the owner once before the new container starts:

```bash
chown -R 10100:10100 /path/to/rastercache /path/to/geopackages
```

## Verify before deploying

Released images are signed (cosign keyless) by the Docker Release workflow on
`master` and carry SBOM + SLSA provenance attestations. A tag such as `2.0.2`
or `latest` is mutable; a digest is not. So verify the tag once, then deploy
the digest it pointed to:

```bash
nix develop                    # provides cosign + trivy
make verify-image TAG=2.0.2    # or TAG=2.0.2-ubuntu
```

`make verify-image` (`scripts/verify-image.sh`):

1. checks the signature against the **exact** signer identity
   `https://github.com/jobrunner/ortus/.github/workflows/docker-release.yml@refs/heads/master`
   — an image signed by any other workflow or branch fails,
2. takes the digest from the verified signature (not from a second registry
   lookup),
3. scans exactly that digest with Trivy — every published platform
   (amd64 and arm64), since the host picks its own from the multi-arch index —
   and fails on fixable CRITICAL/HIGH/MEDIUM/LOW findings, the same policy as the CI gate,
4. prints the reference to deploy, e.g.
   `ghcr.io/jobrunner/ortus@sha256:dbbc2f22…`.

Put that digest reference into `docker run` / `image:` instead of the tag. The
Docker host needs nothing extra: it pulls by digest, and the registry
guarantees the content matches it. An update is then a deliberate change of
the digest after the next `make verify-image`, not a silent re-pull of
`latest`.

Without the Makefile, the signature check alone is:

```bash
cosign verify ghcr.io/jobrunner/ortus:2.0.2 \
  --certificate-identity https://github.com/jobrunner/ortus/.github/workflows/docker-release.yml@refs/heads/master \
  --certificate-oidc-issuer https://token.actions.githubusercontent.com
```

The SBOM and provenance are BuildKit attestations in the image index (covered
by the signature, which signs the index digest):

```bash
docker buildx imagetools inspect ghcr.io/jobrunner/ortus:2.0.2 --format '{{ json .SBOM }}'
docker buildx imagetools inspect ghcr.io/jobrunner/ortus:2.0.2 --format '{{ json .Provenance }}'
```

## Verify after deploying

A clean log right after `docker compose up` doesn't prove much: some failures only
appear under load. Up to v2.0.2 the coordinate transformer broke after the first
burst of parallel requests, and from then on every non-WGS84 query came back
incomplete. The smoke test provokes exactly that and then checks the answers:

```bash
make smoke URL=https://ortus.example.org
# or without make:
scripts/smoke.sh https://ortus.example.org
```

`scripts/smoke.sh` sends only GET requests (needs `curl` and `jq`):

1. waits until `/health` reports `ready` (up to 35 min by default, because large
   raster bundles unpack on start; `SMOKE_READY_TIMEOUT` in seconds),
2. fires a burst of parallel `srid=25832` queries (`SMOKE_BURST`, default 50),
3. queries one point as `lon/lat`, `x/y/srid=25832` and `mgrs` and requires the
   `wgs84` block (matching the point), the `gazetteer` block and the **same** sources
   in all three answers,
4. checks `/api/v1/gazetteer` with a projected coordinate and
   `components.transformer` in `/health`.

The default point is Frankfurt am Main. Use `SMOKE_LON`/`SMOKE_LAT`,
`SMOKE_UTM_X`/`SMOKE_UTM_Y` (EPSG:25832) and `SMOKE_MGRS` for a different one,
`SMOKE_EXPECT_SOURCES=a,b` to require specific sources, and `SMOKE_GAZETTEER=0` for
an instance without the gazetteer. Exit code `0` means OK.

CI runs the same script against every freshly built image with small fixtures
(`make smoke-image IMAGE=…`, `scripts/smoke-image.sh`).
