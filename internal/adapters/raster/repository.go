package raster

import (
	"archive/zip"
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"github.com/jobrunner/geotiff"

	"github.com/jobrunner/ortus/internal/domain"
	"github.com/jobrunner/ortus/internal/ports/output"
)

// Repository implements output.SpatialSource for raster bundles (*.zip).
type Repository struct {
	mu             sync.RWMutex
	sources        map[string]*bundle
	cacheDir       string // parent dir for per-bundle unpack directories
	tracer         output.Tracer
	logger         *slog.Logger
	tileCacheSize  int            // open-handle LRU bound for tiled layers (0 → default)
	maxBundleBytes int64          // per-bundle extraction cap; 0 → defaultMaxBundleBytes
	persistent     bool           // content-addressed cache: reuse extractions across restarts
	prune          bool           // remove older cached extractions of a source after a new one loads
	blocks         *geotiff.Cache // decoded blocks, shared by every dataset of every bundle
}

type bundle struct {
	source *domain.Source
	dir    string // unpacked directory (removed on Close only in ephemeral mode)
	layers map[string]*rasterLayer
}

type rasterLayer struct {
	ds      *geotiff.Dataset
	band    int // 0-based band index
	nodata  *float64
	mapping map[int64]map[string]interface{}

	// Continuous layers (value_type: continuous) return the sampled pixel value
	// directly as a float instead of looking it up in mapping. outputProp is the
	// Feature property name (default "value"); the returned value is
	// raw*scale + offset.
	continuous bool
	outputProp string
	scale      float64
	offset     float64

	// tiles is set for a multi-tile continuous layer. When non-nil, ds is nil and
	// QueryPoint routes to the tile covering the point instead.
	tiles *tileset
}

// NewRepository creates a raster bundle repository. cacheDir is where bundle
// ZIPs are unpacked; "" uses the OS temp dir.
func NewRepository(cacheDir string) *Repository {
	return &Repository{
		sources:  make(map[string]*bundle),
		cacheDir: cacheDir,
		blocks:   geotiff.NewCache(defaultBlockCacheBytes),
		tracer:   output.NoOpTracer{},
		logger:   slog.New(slog.NewTextHandler(io.Discard, nil)),
	}
}

// SetTracer wires a tracer in. Pass output.NoOpTracer{} to disable.
func (r *Repository) SetTracer(t output.Tracer) {
	if t == nil {
		t = output.NoOpTracer{}
	}
	r.tracer = t
}

// SetLogger wires an operator-facing logger (extract vs. reuse decisions). Pass a
// discard logger to silence. Defaults to discard.
func (r *Repository) SetLogger(l *slog.Logger) {
	if l == nil {
		l = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	r.logger = l
}

// SetPersistent enables the content-addressed extraction cache: bundles unpack
// into <cacheDir>/<id>@<fingerprint> and are reused across restarts, re-extracting
// only when the ZIP content changes. Requires a durable cacheDir (a mounted
// volume). Off by default (per-Open ephemeral temp dirs). Set before sources load.
func (r *Repository) SetPersistent(v bool) { r.persistent = v }

// SetPrune enables removal of older cached extractions of a source after a new
// fingerprint loads (persistent mode only). Off by default: pruning is unsafe
// during overlapping rolling updates on a shared volume (an old container still
// lazily opens tiles from its extraction). Only enable when starts never overlap.
// Set before load.
func (r *Repository) SetPrune(v bool) { r.prune = v }

// SetTileCacheSize sets the open-handle LRU bound applied to tiled layers loaded
// afterwards. A value <= 0 leaves the default. Applies at layer-open time, so set
// it before sources load.
func (r *Repository) SetTileCacheSize(n int) { r.tileCacheSize = n }

// SetMaxBundleBytes sets the per-bundle extracted-size cap (a decompression-bomb
// guard). A value <= 0 leaves the default (8 GiB). Raise it for large trusted
// bundles such as continental DEM tile sets. Set before sources load.
func (r *Repository) SetMaxBundleBytes(n int64) { r.maxBundleBytes = n }

// bundleCap returns the effective per-bundle extraction cap.
func (r *Repository) bundleCap() int64 {
	if r.maxBundleBytes > 0 {
		return r.maxBundleBytes
	}
	return defaultMaxBundleBytes
}

// tempDirPrefix is the prefix of the per-bundle unpack directories in EPHEMERAL
// mode. Kept in one place so CleanupOrphaned can find them. (The persistent-mode
// prefixes/markers live in cache.go alongside the caching logic.)
const tempDirPrefix = "ortus-raster-"

// cacheRoot is where unpack dirs live (the OS temp dir when cacheDir is "").
func (r *Repository) cacheRoot() string {
	if r.cacheDir != "" {
		return r.cacheDir
	}
	return os.TempDir()
}

// CleanupOrphaned removes leftover unpack directories from a previous run that
// crashed before cleanup. In EPHEMERAL mode it removes ALL ortus-raster-* dirs
// (Close is the only normal cleanup, so a SIGKILL/OOM/panic would otherwise leak
// them). In PERSISTENT mode it removes ONLY the in-progress .ortus-raster-tmp-*
// extraction dirs (a crash before the atomic rename) and NEVER the completed
// <id>@<fingerprint> caches — those are the whole point. Call once at startup,
// before loading.
func (r *Repository) CleanupOrphaned() (int, error) {
	glob := tempDirPrefix + "*"
	if r.persistent {
		glob = persistentTempPrefix + "*"
	}
	matches, err := filepath.Glob(filepath.Join(r.cacheRoot(), glob))
	if err != nil {
		return 0, err
	}
	removed := 0
	for _, m := range matches {
		// Lstat (not Stat) so a symlink matching the prefix is skipped rather
		// than followed — our unpack dirs are always real directories.
		info, statErr := os.Lstat(m)
		if statErr != nil || !info.IsDir() {
			continue
		}
		if err := os.RemoveAll(m); err != nil {
			return removed, err
		}
		removed++
	}
	return removed, nil
}

// Supports reports whether this adapter handles the path. Raster bundles are
// ZIP archives.
func (r *Repository) Supports(path string) bool {
	return strings.EqualFold(filepath.Ext(path), ".zip")
}

// Prepare is a no-op: a raster source is ready as soon as it is opened.
func (r *Repository) Prepare(_ context.Context, _ string, _ string) error {
	return nil
}

// Open unpacks (ephemeral mode) or reuses a content-addressed extraction
// (persistent mode) of a raster bundle and returns its domain.Source.
func (r *Repository) Open(ctx context.Context, path string) (*domain.Source, error) {
	_, span := r.tracer.Start(ctx, "raster.Open",
		output.WithAttributes(output.String("ortus.source.path", path)),
	)
	defer span.End()

	sourceID := domain.DeriveSourceID(path)

	r.mu.RLock()
	existing, ok := r.sources[sourceID]
	r.mu.RUnlock()
	if ok {
		span.AddEvent("already_open")
		return existing.source, nil
	}

	var (
		b   *bundle
		err error
	)
	if r.persistent {
		b, err = r.openPersistent(sourceID, path, span)
	} else {
		b, err = r.openEphemeral(sourceID, path)
	}
	if err != nil {
		span.RecordError(err)
		span.SetStatus(output.StatusError, "open failed")
		return nil, err
	}

	r.mu.Lock()
	if winner, raced := r.sources[sourceID]; raced {
		// Lost a concurrent Open for the same source — discard our bundle. Close our
		// own handles either way; only remove the dir in ephemeral mode. In
		// persistent mode b.dir is the SHARED cache the winner is using — never
		// remove it.
		r.mu.Unlock()
		b.closeFiles()
		if !r.persistent {
			_ = os.RemoveAll(b.dir)
		}
		span.AddEvent("lost_open_race")
		return winner.source, nil
	}
	r.sources[sourceID] = b
	r.mu.Unlock()

	span.SetAttributes(
		output.String("ortus.source.id", b.source.ID),
		output.Int("ortus.layers.count", len(b.source.Layers)),
	)
	return b.source, nil
}

// loadBundle reads and validates the manifest of an ALREADY-unpacked dir and opens
// its layer COG handles. Shared by the fresh-extract and cache-reuse paths; it does
// not touch r.sources, so a failure leaves no partial registration behind.
func (r *Repository) loadBundle(dir, sourceID, path string) (*bundle, error) {
	rawManifest, err := readFileLimited(filepath.Join(dir, manifestName), maxManifestBytes)
	if err != nil {
		return nil, fmt.Errorf("reading %s: %w", manifestName, err)
	}
	m, err := parseAndValidateManifest(rawManifest)
	if err != nil {
		return nil, err
	}

	// The bundle filename stem must equal the manifest id so the registry's
	// filename-based dedup (derive*ID) stays consistent.
	if m.ID != sourceID {
		return nil, fmt.Errorf("bundle filename stem %q does not match manifest id %q", sourceID, m.ID)
	}

	srid, err := parseEPSG(m.CRS)
	if err != nil {
		return nil, err
	}

	b := &bundle{
		dir:    dir,
		layers: make(map[string]*rasterLayer),
	}
	src := &domain.Source{
		ID:      m.ID,
		Name:    m.Name,
		Path:    path,
		Kind:    domain.SourceKindRaster,
		Indexed: true,
		License: domain.License{Name: m.License.Name, URL: m.License.URL, Attribution: m.License.Attribution},
		Metadata: domain.Metadata{
			Title:       m.Name,
			Description: m.Description,
		},
	}

	seen := make(map[string]bool, len(m.Layers))
	for i := range m.Layers {
		spec := m.Layers[i]
		if seen[spec.ID] {
			return nil, fmt.Errorf("duplicate layer id %q", spec.ID)
		}
		seen[spec.ID] = true

		if spec.Sampling != "" && spec.Sampling != "nearest" {
			return nil, fmt.Errorf("layer %q: sampling %q not supported (only nearest)", spec.ID, spec.Sampling)
		}

		rl, err := r.openLayer(dir, spec)
		if err != nil {
			b.closeFiles() // release any COGs already opened
			return nil, err
		}
		b.layers[spec.ID] = rl

		src.Layers = append(src.Layers, domain.Layer{
			Name:         spec.ID,
			Description:  spec.Description,
			GeometryType: string(domain.GeomRaster),
			SRID:         srid,
			HasIndex:     true,
		})
	}

	b.source = src
	return b, nil
}

// continuousParams resolves a continuous layer's output property name and linear
// scale/offset, applying the defaults (property "value", scale 1, offset 0).
func continuousParams(spec layerSpec) (outputProp string, scale, offset float64) {
	outputProp = spec.OutputProperty
	if outputProp == "" {
		outputProp = "value"
	}
	scale = 1.0
	if spec.Scale != nil {
		scale = *spec.Scale
	}
	offset = 0.0
	if spec.Offset != nil {
		offset = *spec.Offset
	}
	return outputProp, scale, offset
}

// openTiledLayer builds a multi-tile continuous layer: it records the tile set
// under the bundle's tile directory (no COGs opened yet; they are opened lazily
// through the LRU on first query).
func (r *Repository) openTiledLayer(dir string, spec layerSpec) (*rasterLayer, error) {
	if !spec.isContinuous() {
		return nil, fmt.Errorf("layer %q: tiles require value_type continuous", spec.ID)
	}
	band := spec.Band
	if band == 0 {
		band = 1
	}
	outputProp, scale, offset := continuousParams(spec)
	tileDir, err := safeJoin(dir, spec.Tiles.Dir)
	if err != nil {
		return nil, err
	}
	ts, err := newTileset(tileDir, *spec.Tiles, band-1, spec.Nodata, outputProp, scale, offset, r.tileCacheSize)
	if err != nil {
		return nil, fmt.Errorf("layer %q: %w", spec.ID, err)
	}
	ts.blocks = r.blocks
	return &rasterLayer{
		band:       band - 1,
		nodata:     spec.Nodata,
		continuous: true,
		outputProp: outputProp,
		scale:      scale,
		offset:     offset,
		tiles:      ts,
	}, nil
}

// openLayer opens one COG and resolves its value mapping.
func (r *Repository) openLayer(dir string, spec layerSpec) (*rasterLayer, error) {
	if spec.Tiles != nil {
		return r.openTiledLayer(dir, spec)
	}

	cogPath, err := safeJoin(dir, spec.File)
	if err != nil {
		return nil, err
	}
	ds, err := openDataset(cogPath, r.blocks)
	if err != nil {
		return nil, fmt.Errorf("opening COG %q: %w", spec.File, err)
	}

	band := spec.Band
	if band == 0 {
		band = 1
	}
	if band > ds.BandCount() {
		_ = ds.Close()
		return nil, fmt.Errorf("layer %q: band %d out of range (COG has %d band(s))", spec.ID, band, ds.BandCount())
	}

	if spec.isContinuous() {
		if err := checkContinuous(ds, fmt.Sprintf("layer %q", spec.ID)); err != nil {
			_ = ds.Close()
			return nil, err
		}
		outputProp, scale, offset := continuousParams(spec)
		return &rasterLayer{
			ds:         ds,
			band:       band - 1,
			nodata:     spec.Nodata,
			continuous: true,
			outputProp: outputProp,
			scale:      scale,
			offset:     offset,
		}, nil
	}

	if err := checkCategorical(ds, fmt.Sprintf("layer %q", spec.ID)); err != nil {
		_ = ds.Close()
		return nil, err
	}
	mapping, err := resolveMapping(spec, func(name string) ([]byte, error) {
		p, perr := safeJoin(dir, name)
		if perr != nil {
			return nil, perr
		}
		return readFileLimited(p, maxManifestBytes)
	})
	if err != nil {
		_ = ds.Close()
		return nil, err
	}

	return &rasterLayer{
		ds:      ds,
		band:    band - 1,
		nodata:  spec.Nodata,
		mapping: mapping,
	}, nil
}

// QueryPoint samples the layer at the coordinate (nearest-neighbor) and maps
// the pixel value to attributes. The coordinate must already be in the layer's
// CRS (the query service transforms it beforehand).
func (r *Repository) QueryPoint(ctx context.Context, sourceID, layerName string, coord domain.Coordinate) ([]domain.Feature, error) {
	_, span := r.tracer.Start(ctx, "raster.QueryPoint",
		output.WithAttributes(
			output.String("ortus.source.id", sourceID),
			output.String("ortus.layer.name", layerName),
		),
	)
	defer span.End()

	layer, err := r.layerOf(sourceID, layerName)
	if err != nil {
		return nil, err
	}

	// Multi-tile continuous layer: route to the tile covering the point.
	if layer.tiles != nil {
		return r.queryTiled(ctx, sourceID, layerName, coord, layer.tiles, span)
	}

	px, py := pixelOf(layer.ds, coord.X, coord.Y)
	if !inside(layer.ds, px, py) {
		// Outside the raster extent — no data, not an error.
		return nil, nil
	}

	v, err := sampleBand(ctx, layer.ds, layer.band, px, py)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(output.StatusError, "sample failed")
		return nil, &domain.QueryError{SourceID: sourceID, Layer: layerName, Err: err}
	}

	if layer.continuous {
		if layer.nodata != nil && v == *layer.nodata {
			return nil, nil // nodata sample — no match
		}
		return []domain.Feature{{
			LayerName:  layerName,
			Properties: map[string]interface{}{layer.outputProp: v*layer.scale + layer.offset},
		}}, nil
	}

	if layer.nodata != nil && v == *layer.nodata {
		return nil, nil // nodata sample — no match
	}
	if v != math.Trunc(v) {
		err := fmt.Errorf("pixel value %v is not an integer (categorical layers map integer classes)", v)
		span.RecordError(err)
		span.SetStatus(output.StatusError, "non-integer value")
		return nil, &domain.QueryError{SourceID: sourceID, Layer: layerName, Err: err}
	}
	value := int64(v)

	props, ok := layer.mapping[value]
	if !ok {
		err := fmt.Errorf("pixel value %d has no mapping entry (raster and legend disagree)", value)
		span.RecordError(err)
		span.SetStatus(output.StatusError, "unmapped value")
		return nil, &domain.QueryError{SourceID: sourceID, Layer: layerName, Err: err}
	}

	return []domain.Feature{{
		ID:         value,
		LayerName:  layerName,
		Properties: props,
	}}, nil
}

// layerOf resolves a loaded bundle's layer, shared by the query and coverage
// paths so they can never disagree about which layer they are talking about.
func (r *Repository) layerOf(sourceID, layerName string) (*rasterLayer, error) {
	r.mu.RLock()
	b, ok := r.sources[sourceID]
	r.mu.RUnlock()
	if !ok {
		return nil, domain.ErrSourceNotFound
	}
	layer, ok := b.layers[layerName]
	if !ok {
		return nil, domain.ErrLayerNotFound
	}
	return layer, nil
}

// CoverageAt reports whether a layer has data coverage at coord, regardless of
// whether the pixel there holds a value.
//
// QueryPoint returns "no feature" for two unrelated reasons — the point is beyond
// the raster's footprint, or it is inside and the pixel is nodata — and a caller
// that has to distinguish them cannot, because both arrive as an empty result.
// For a DEM that difference is the whole question: nodata inside the footprint is
// water, outside it is simply unknown.
//
// This walks the same tile/extent lookup as QueryPoint (minus the pixel read) so
// the two cannot disagree about where coverage ends.
func (r *Repository) CoverageAt(sourceID, layerName string, coord domain.Coordinate) (bool, error) {
	layer, err := r.layerOf(sourceID, layerName)
	if err != nil {
		return false, err
	}

	if ts := layer.tiles; ts != nil {
		hit, found, err := ts.locate(coord.X, coord.Y)
		if err != nil {
			return false, &domain.QueryError{SourceID: sourceID, Layer: layerName, Err: err}
		}
		if found {
			ts.release(hit.key)
		}
		return found, nil
	}

	px, py := pixelOf(layer.ds, coord.X, coord.Y)
	return inside(layer.ds, px, py), nil
}

// queryTiled samples a multi-tile continuous layer: it routes the point to the
// tile holding it (see tileset.locate), opens it via the LRU, and decodes the
// sample. A point no present tile holds yields no feature, not an error. That
// absence alone does not say WHICH of the two it was — CoverageAt answers that,
// and for a DEM the difference is water versus unknown.
func (r *Repository) queryTiled(ctx context.Context, sourceID, layerName string, coord domain.Coordinate, ts *tileset, span output.Span) ([]domain.Feature, error) {
	hit, found, err := ts.locate(coord.X, coord.Y)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(output.StatusError, "tile open failed")
		return nil, &domain.QueryError{SourceID: sourceID, Layer: layerName, Err: err}
	}
	if !found {
		return nil, nil // no tile holds this point — outside coverage (see CoverageAt)
	}
	defer ts.release(hit.key) // keep the tile pinned (uncloseable) until the read is done
	// Clustered samples (elevation + 3×3 exposure) share a block, which the
	// repository's block cache decodes once.
	v, err := sampleBand(ctx, hit.tile.ds, ts.band, hit.px, hit.py)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(output.StatusError, "sample failed")
		return nil, &domain.QueryError{SourceID: sourceID, Layer: layerName, Err: err}
	}
	if ts.nodata != nil && v == *ts.nodata {
		return nil, nil // nodata sample — no match
	}
	return []domain.Feature{{
		LayerName:  layerName,
		Properties: map[string]interface{}{ts.outputProp: v*ts.scale + ts.offset},
	}}, nil
}

// Close releases the bundle's COG handles. In EPHEMERAL mode it also removes the
// unpacked directory; in PERSISTENT mode the directory is a shared content cache
// that must survive (reused on the next start), so only the handles are released.
func (r *Repository) Close(ctx context.Context, sourceID string) error {
	_, span := r.tracer.Start(ctx, "raster.Close",
		output.WithAttributes(output.String("ortus.source.id", sourceID)),
	)
	defer span.End()

	r.mu.Lock()
	b, ok := r.sources[sourceID]
	if ok {
		delete(r.sources, sourceID)
	}
	r.mu.Unlock()
	if !ok {
		return nil
	}

	b.closeFiles()
	if !r.persistent && b.dir != "" {
		if err := os.RemoveAll(b.dir); err != nil {
			span.RecordError(err)
		}
	}
	return nil
}

func (b *bundle) closeFiles() {
	for _, l := range b.layers {
		if l.ds != nil {
			_ = l.ds.Close()
		}
		if l.tiles != nil {
			l.tiles.close() // release the tile LRU's open handles
		}
	}
}

// parseEPSG parses an "EPSG:<n>" CRS string into its numeric SRID.
func parseEPSG(crs string) (int, error) {
	const prefix = "EPSG:"
	if !strings.HasPrefix(crs, prefix) {
		return 0, fmt.Errorf("unsupported CRS %q (expected EPSG:<code>)", crs)
	}
	n, err := strconv.Atoi(strings.TrimPrefix(crs, prefix))
	if err != nil {
		return 0, fmt.Errorf("invalid EPSG code in CRS %q: %w", crs, err)
	}
	return n, nil
}

// safeJoin joins rel onto base, rejecting absolute paths and traversal that
// would escape base (zip-slip / path-traversal guard).
func safeJoin(base, rel string) (string, error) {
	if rel == "" {
		return "", errors.New("empty relative path")
	}
	clean := filepath.Clean(rel)
	if filepath.IsAbs(clean) || clean == ".." || strings.HasPrefix(clean, ".."+string(os.PathSeparator)) {
		return "", fmt.Errorf("illegal path %q escapes bundle", rel)
	}
	joined := filepath.Join(base, clean)
	if joined != base && !strings.HasPrefix(joined, base+string(os.PathSeparator)) {
		return "", fmt.Errorf("illegal path %q escapes bundle", rel)
	}
	return joined, nil
}

// Extraction bounds — defense-in-depth against decompression bombs. Bundles
// come from trusted storage, but a corrupt/hostile archive must not exhaust the
// host's disk.
const (
	defaultMaxBundleBytes = 8 << 30  // 8 GiB total extracted per bundle (default)
	maxManifestBytes      = 16 << 20 // 16 MiB for the manifest itself
)

// unzip extracts a ZIP archive into dest, guarding against zip-slip and bounding
// the total extracted size.
func unzip(src, dest string, maxBundleBytes int64) error {
	zr, err := zip.OpenReader(src)
	if err != nil {
		return err
	}
	defer func() { _ = zr.Close() }()

	var total int64
	for _, f := range zr.File {
		target, err := safeJoin(dest, f.Name)
		if err != nil {
			return err
		}
		if f.FileInfo().IsDir() {
			if err := os.MkdirAll(target, 0o750); err != nil {
				return err
			}
			continue
		}
		if err := os.MkdirAll(filepath.Dir(target), 0o750); err != nil {
			return err
		}
		n, err := extractFile(f, target, maxBundleBytes-total)
		if err != nil {
			return err
		}
		total += n
		if total > maxBundleBytes {
			return fmt.Errorf("bundle exceeds maximum extracted size of %d bytes", maxBundleBytes)
		}
	}
	return nil
}

// extractFile writes one ZIP entry to target, copying at most limit bytes, and
// returns the number of bytes written.
func extractFile(f *zip.File, target string, limit int64) (int64, error) {
	rc, err := f.Open()
	if err != nil {
		return 0, err
	}
	defer func() { _ = rc.Close() }()

	out, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600) //#nosec G304 -- target validated by safeJoin
	if err != nil {
		return 0, err
	}
	defer func() { _ = out.Close() }()

	n, err := io.CopyN(out, rc, limit+1) // +1 so an over-limit entry is detectable
	if err != nil && !errors.Is(err, io.EOF) {
		return n, err
	}
	if n > limit {
		// Fail loudly rather than silently truncate the entry.
		return n, fmt.Errorf("bundle entry %q exceeds the extraction size limit", f.Name)
	}
	return n, nil
}

// readFileLimited reads up to max bytes from path, erroring if the file is
// larger (guards against an oversized manifest / sidecar exhausting memory).
func readFileLimited(path string, limit int64) ([]byte, error) {
	f, err := os.Open(path) //#nosec G304 -- path validated by safeJoin / fixed name under our unpack dir
	if err != nil {
		return nil, err
	}
	defer func() { _ = f.Close() }()

	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return nil, err
	}
	if int64(len(data)) > limit {
		return nil, fmt.Errorf("file %s exceeds maximum size of %d bytes", filepath.Base(path), limit)
	}
	return data, nil
}
