package raster

import (
	"archive/zip"
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/jobrunner/ortus/internal/domain"
	"github.com/jobrunner/ortus/internal/ports/output"
)

// continuousManifest reads the fixture COG (Byte values 100/200/0) as a
// continuous layer, so QueryPoint returns the pixel value directly as a float.
const continuousManifest = `
schema_version: 1
id: regions
name: Test Regions (continuous)
license:
  name: CC0-1.0
  attribution: "© Test"
crs: EPSG:4326
layers:
  - id: main
    file: regions.cog.tif
    band: 1
    nodata: 0
    value_type: continuous
    output_property: meters
`

// TestContinuousSingleCOG exercises the real GeoTIFF read path end
// to end: the west square samples 100, the east 200, and a nodata (0) sample
// yields no feature.
func TestContinuousSingleCOG(t *testing.T) {
	repo, _ := openBundleForTest(t, continuousManifest)

	west, err := repo.QueryPoint(context.Background(), "regions", "main", wgs84c(20, 20))
	if err != nil {
		t.Fatalf("west query: %v", err)
	}
	if len(west) != 1 || west[0].Properties["meters"] != 100.0 {
		t.Fatalf("west = %+v, want meters 100", west)
	}
	east, err := repo.QueryPoint(context.Background(), "regions", "main", wgs84c(80, 20))
	if err != nil {
		t.Fatalf("east query: %v", err)
	}
	if len(east) != 1 || east[0].Properties["meters"] != 200.0 {
		t.Fatalf("east = %+v, want meters 200", east)
	}
	// A 0 pixel is the declared nodata → no feature.
	none, err := repo.QueryPoint(context.Background(), "regions", "main", wgs84c(20, -20))
	if err != nil {
		t.Fatalf("nodata query: %v", err)
	}
	if len(none) != 0 {
		t.Fatalf("nodata = %+v, want no feature", none)
	}
}

// TestContinuousCompressionsAndTypes pins the formats gocog could not read: a
// DEFLATE COG of signed Int16 (negative values, as below-sea-level DEMs carry)
// and a ZSTD COG of Float32 (fractional values). Both fixtures are regions.cog.tif
// rescaled by gdal_translate; the expected values are gdallocationinfo's.
func TestContinuousCompressionsAndTypes(t *testing.T) {
	for _, tc := range []struct {
		fixture    string
		west, east float64
	}{
		{"testdata/regions-int16-deflate.cog.tif", -100, -200},
		{"testdata/regions-float32-zstd.cog.tif", 0.5, 1},
	} {
		t.Run(filepath.Base(tc.fixture), func(t *testing.T) {
			data, err := os.ReadFile(tc.fixture)
			if err != nil {
				t.Fatalf("read fixture: %v", err)
			}
			manifest := strings.Replace(continuousManifest, "file: regions.cog.tif", "file: sample.cog.tif", 1)
			zipPath := buildBundleFiles(t, t.TempDir(), "regions", map[string]string{
				manifestName:     manifest,
				"sample.cog.tif": string(data),
			})
			repo := NewRepository(t.TempDir())
			t.Cleanup(func() { _ = repo.Close(context.Background(), "regions") })
			if _, err := repo.Open(context.Background(), zipPath); err != nil {
				t.Fatalf("Open: %v", err)
			}
			for _, p := range []struct {
				lon  float64
				want float64
			}{{20, tc.west}, {80, tc.east}} {
				got, err := repo.QueryPoint(context.Background(), "regions", "main", wgs84c(p.lon, 20))
				if err != nil {
					t.Fatalf("QueryPoint(%v): %v", p.lon, err)
				}
				if len(got) != 1 || got[0].Properties["meters"] != p.want {
					t.Errorf("QueryPoint(%v) = %+v, want meters %v", p.lon, got, p.want)
				}
			}
			none, err := repo.QueryPoint(context.Background(), "regions", "main", wgs84c(20, -20))
			if err != nil || len(none) != 0 {
				t.Errorf("nodata sample = (%+v, %v), want no feature", none, err)
			}
		})
	}
}

// TestContinuousScaleOffset checks the linear transform out = raw*scale + offset.
func TestContinuousScaleOffset(t *testing.T) {
	manifest := `
schema_version: 1
id: regions
name: Scaled
license: { name: CC0-1.0 }
crs: EPSG:4326
layers:
  - id: main
    file: regions.cog.tif
    band: 1
    value_type: continuous
    output_property: meters
    scale: 0.5
    offset: 3
`
	repo, _ := openBundleForTest(t, manifest)
	got, err := repo.QueryPoint(context.Background(), "regions", "main", wgs84c(20, 20))
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	// raw one-hundred with scale one-half and offset three yields fifty-three.
	if len(got) != 1 || got[0].Properties["meters"] != 53.0 {
		t.Fatalf("got %+v, want meters 53", got)
	}
}

// TestElevationSourceIntegration binds the ElevationSampler port to the
// continuous bundle and checks the sea-level convention + license passthrough.
func TestElevationSourceIntegration(t *testing.T) {
	repo, _ := openBundleForTest(t, continuousManifest)
	es, err := repo.NewElevationSource("regions", "main", "")
	if err != nil {
		t.Fatalf("NewElevationSource: %v", err)
	}
	if es.License().Attribution != "© Test" {
		t.Errorf("license = %+v, want '© Test'", es.License())
	}
	r, cov, err := es.ElevationAt(context.Background(), wgs84c(20, 20))
	if err != nil || cov != output.ElevationMeasured || r.Meters != 100.0 {
		t.Fatalf("ElevationAt(west) = (%+v,%v,%v), want meters 100 / measured", r, cov, err)
	}
	if r.HasAccuracy {
		t.Errorf("HasAccuracy = true without an accuracy layer, want false")
	}
	// A nodata pixel INSIDE the raster reports NoData, which is what the sea-level
	// convention is keyed on — the raster covers this point and holds no value.
	r, cov, err = es.ElevationAt(context.Background(), wgs84c(20, -20))
	if err != nil || cov != output.ElevationNoData || r.Meters != 0 {
		t.Fatalf("ElevationAt(nodata) = (%+v,%v,%v), want meters 0 / nodata", r, cov, err)
	}
	// This fixture spans the whole globe, so it has no "outside" to test; the
	// nodata pixel is still covered, which is what keys the sea-level reading.
	if covered, err := es.CoveredAt(context.Background(), wgs84c(20, -20)); err != nil || !covered {
		t.Errorf("CoveredAt(nodata pixel) = (%v,%v), want true — the raster does cover it", covered, err)
	}
}

// TestElevationSourceWithAccuracy binds a second continuous layer as the
// per-point accuracy source and checks HasAccuracy + the sampled value.
func TestElevationSourceWithAccuracy(t *testing.T) {
	// Two layers off the same fixture: "main" as elevation, "acc" as accuracy
	// (scaled so the sampled value differs and proves it's the accuracy layer).
	manifest := `
schema_version: 1
id: regions
name: DEM+acc
license: { name: CC0-1.0 }
crs: EPSG:4326
layers:
  - id: main
    file: regions.cog.tif
    band: 1
    value_type: continuous
    output_property: meters
  - id: acc
    file: regions.cog.tif
    band: 1
    value_type: continuous
    output_property: accuracy_m
    scale: 0.1
`
	repo, _ := openBundleForTest(t, manifest)
	es, err := repo.NewElevationSource("regions", "main", "acc")
	if err != nil {
		t.Fatalf("NewElevationSource: %v", err)
	}
	r, cov, err := es.ElevationAt(context.Background(), wgs84c(20, 20))
	if err != nil || cov != output.ElevationMeasured {
		t.Fatalf("ElevationAt = (%+v,%v,%v)", r, cov, err)
	}
	if r.Meters != 100.0 {
		t.Errorf("meters = %v, want 100", r.Meters)
	}
	// acc layer = 100 * 0.1 = 10.0
	if !r.HasAccuracy || r.AccuracyM != 10.0 {
		t.Errorf("accuracy = (%v, has=%v), want 10.0/true", r.AccuracyM, r.HasAccuracy)
	}
}

// TestNewElevationSourceRejectsCategorical guards the startup check: a
// categorical layer cannot be bound as an elevation source.
func TestNewElevationSourceRejectsCategorical(t *testing.T) {
	repo, _ := openBundleForTest(t, validManifest) // categorical mapping
	if _, err := repo.NewElevationSource("regions", "main", ""); err == nil {
		t.Fatal("expected error binding a categorical layer as elevation, got nil")
	}
}

// TestBundleExtractionCap covers the configurable per-bundle extraction cap: a
// tiny cap rejects the bundle (decompression-bomb guard), a generous one admits
// it. This is what lets large trusted DEM bundles load.
func TestBundleExtractionCap(t *testing.T) {
	dir := t.TempDir()
	zipPath := buildBundle(t, dir, "regions", validManifest)

	tiny := NewRepository(t.TempDir())
	tiny.SetMaxBundleBytes(1024) // 1 KiB — far below the fixture COG
	t.Cleanup(func() { _ = tiny.Close(context.Background(), "regions") })
	if _, err := tiny.Open(context.Background(), zipPath); err == nil {
		t.Fatal("expected an extraction-cap error with a 1 KiB cap, got nil")
	}

	ok := NewRepository(t.TempDir())
	ok.SetMaxBundleBytes(64 << 20) // 64 MiB — ample
	t.Cleanup(func() { _ = ok.Close(context.Background(), "regions") })
	if _, err := ok.Open(context.Background(), zipPath); err != nil {
		t.Fatalf("open with a generous cap should succeed: %v", err)
	}
}

// buildTiledBundle writes a bundle whose COG lives under tiles/<name> so the
// tiles layer can route to it.
func buildTiledBundle(t *testing.T, dir, id, manifestYAML string, tileNames []string) string {
	t.Helper()
	cog, err := os.ReadFile(cogFixture)
	if err != nil {
		t.Fatalf("read fixture COG: %v", err)
	}
	zipPath := filepath.Join(dir, id+".zip")
	zf, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = zf.Close() }()
	zw := zip.NewWriter(zf)
	write := func(name string, data []byte) {
		w, werr := zw.Create(name)
		if werr != nil {
			t.Fatal(werr)
		}
		if _, werr := w.Write(data); werr != nil {
			t.Fatal(werr)
		}
	}
	write(manifestName, []byte(manifestYAML))
	for _, n := range tileNames {
		write("tiles/"+n, cog)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return zipPath
}

const tiledManifest = `
schema_version: 1
id: dem
name: Tiled DEM
license: { name: CC0-1.0 }
crs: EPSG:4326
layers:
  - id: elevation
    value_type: continuous
    output_property: meters
    nodata: 0
    tiles:
      dir: tiles
      pattern: "{ns}{lat}_{ew}{lon}.tif"
      grid_deg: 1
`

// TestTiledLayerRouting builds a tiled bundle with a single present tile and
// checks routing: a point in the present tile samples it; a point whose tile is
// absent returns no feature (sea-level convention).
func TestTiledLayerRouting(t *testing.T) {
	dir := t.TempDir()
	// The point (lon 20.5, lat 20.5) routes to cell N20_E020.
	zipPath := buildTiledBundle(t, dir, "dem", tiledManifest, []string{"N20_E020.tif"})

	repo := NewRepository(t.TempDir())
	t.Cleanup(func() { _ = repo.Close(context.Background(), "dem") })
	if _, err := repo.Open(context.Background(), zipPath); err != nil {
		t.Fatalf("Open: %v", err)
	}

	// Present tile → the global fixture's west square (value 100) at (20.5,20.5).
	got, err := repo.QueryPoint(context.Background(), "dem", "elevation", wgs84c(20.5, 20.5))
	if err != nil {
		t.Fatalf("present-tile query: %v", err)
	}
	if len(got) != 1 || got[0].Properties["meters"] != 100.0 {
		t.Fatalf("present tile = %+v, want meters 100", got)
	}

	// Absent tile (N20_E080) → no feature.
	none, err := repo.QueryPoint(context.Background(), "dem", "elevation", wgs84c(80.5, 20.5))
	if err != nil {
		t.Fatalf("absent-tile query: %v", err)
	}
	if len(none) != 0 {
		t.Fatalf("absent tile = %+v, want no feature", none)
	}

	// The two ways QueryPoint says "no feature" are different facts, and a tiled
	// DEM is where the difference is real: an absent tile is the coverage edge,
	// while a nodata pixel inside a present tile is water the DEM surveyed.
	// CoverageAt is what tells them apart.
	if covered, err := repo.CoverageAt("dem", "elevation", wgs84c(80.5, 20.5)); err != nil || covered {
		t.Errorf("CoverageAt(absent tile) = (%v,%v), want false — this is the DEM's edge, not sea", covered, err)
	}
	if covered, err := repo.CoverageAt("dem", "elevation", wgs84c(20.5, 20.5)); err != nil || !covered {
		t.Errorf("CoverageAt(present tile) = (%v,%v), want true", covered, err)
	}

	// And the sampler turns that into the tri-state the gazetteer keys on.
	es, err := repo.NewElevationSource("dem", "elevation", "")
	if err != nil {
		t.Fatalf("NewElevationSource: %v", err)
	}
	if _, cov, err := es.ElevationAt(context.Background(), wgs84c(80.5, 20.5)); err != nil || cov != output.ElevationUnknown {
		t.Errorf("ElevationAt(absent tile) coverage = %v (err %v), want unknown — NOT sea level", cov, err)
	}
	if _, cov, err := es.ElevationAt(context.Background(), wgs84c(20.5, 20.5)); err != nil || cov != output.ElevationMeasured {
		t.Errorf("ElevationAt(present tile) coverage = %v (err %v), want measured", cov, err)
	}
}

// TestTiledLayerIntegerLatitude pins the cell routing on a whole-degree latitude.
// A tile spans [south, north] and its row is
// floor((north-lat)/res), so the north edge is row 0 and the south edge is one
// past the last row. A point on lat 48.0 therefore lies in N47 (its top row), not
// N48 — routing it to N48 read past the image and reported the DEM as absent
// along every whole-degree parallel. Longitude has no such edge: the west edge is
// column 0 of the tile the floor already picks.
func TestTiledLayerIntegerLatitude(t *testing.T) {
	dir := t.TempDir()
	// N47_E010: top row 111, rest 222. N48_E010: all 333. Exact 1° cell bounds.
	zipPath := buildTiledBundleFrom(t, dir, "dem", tiledManifest, map[string]string{
		"N47_E010.tif": "testdata/tile-n47-e010.cog.tif",
		"N48_E010.tif": "testdata/tile-n48-e010.cog.tif",
	})

	repo := NewRepository(t.TempDir())
	t.Cleanup(func() { _ = repo.Close(context.Background(), "dem") })
	if _, err := repo.Open(context.Background(), zipPath); err != nil {
		t.Fatalf("Open: %v", err)
	}

	cases := []struct {
		name     string
		lon, lat float64
		want     float64
	}{
		{"whole-degree latitude → top row of the cell below", 10.5, 48.0, 111},
		{"just north of it → bottom of the cell above", 10.5, 48.0001, 333},
		{"just south of it → still the top row below", 10.5, 47.9999, 111},
		{"whole-degree longitude → west column of its own cell", 10.0, 47.5, 222},
	}
	for _, c := range cases {
		got, err := repo.QueryPoint(context.Background(), "dem", "elevation", wgs84c(c.lon, c.lat))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if len(got) != 1 || got[0].Properties["meters"] != c.want {
			t.Errorf("%s: QueryPoint(%g,%g) = %+v, want meters %g", c.name, c.lon, c.lat, got, c.want)
		}
		if covered, err := repo.CoverageAt("dem", "elevation", wgs84c(c.lon, c.lat)); err != nil || !covered {
			t.Errorf("%s: CoverageAt(%g,%g) = (%v,%v), want true", c.name, c.lon, c.lat, covered, err)
		}
	}
}

// TestTiledPixelIsPointRim covers point-registered tiles laid out like the
// Copernicus DEM: pixel centers on the 0.25° grid starting at the cell's
// whole-degree NW corner, so each tile's footprint is shifted half a pixel
// north-west of its grid cell. A point in the half-pixel rim along a cell's south
// or east edge is nearest to a center of the NEIGHBORING tile; routing by the
// grid cell alone lands outside the tile it picked and reported no data there.
func TestTiledPixelIsPointRim(t *testing.T) {
	dir := t.TempDir()
	// Values are tag*100 + row*10 + col; tags: N47_E010=1, N48_E010=2, N47_E011=3.
	zipPath := buildTiledBundleFrom(t, dir, "dem", tiledManifest, map[string]string{
		"N47_E010.tif": "testdata/point-n47-e010.cog.tif",
		"N48_E010.tif": "testdata/point-n48-e010.cog.tif",
		"N47_E011.tif": "testdata/point-n47-e011.cog.tif",
	})

	repo := NewRepository(t.TempDir())
	t.Cleanup(func() { _ = repo.Close(context.Background(), "dem") })
	if _, err := repo.Open(context.Background(), zipPath); err != nil {
		t.Fatalf("Open: %v", err)
	}

	cases := []struct {
		name     string
		lon, lat float64
		want     float64
	}{
		{"nearest center inside the cell", 10.2, 47.8, 111},
		{"whole-degree corner is the first center", 10.0, 48.0, 100},
		{"rim below N48 → N47's top row", 10.2, 48.1, 101},
		{"rim east of E010 → E011's west column", 10.9, 47.5, 320},
	}
	for _, c := range cases {
		got, err := repo.QueryPoint(context.Background(), "dem", "elevation", wgs84c(c.lon, c.lat))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if len(got) != 1 || got[0].Properties["meters"] != c.want {
			t.Errorf("%s: QueryPoint(%g,%g) = %+v, want meters %g", c.name, c.lon, c.lat, got, c.want)
		}
		if covered, err := repo.CoverageAt("dem", "elevation", wgs84c(c.lon, c.lat)); err != nil || !covered {
			t.Errorf("%s: CoverageAt(%g,%g) = (%v,%v), want true", c.name, c.lon, c.lat, covered, err)
		}
	}

	// The rim along an edge with NO neighboring tile is beyond the DEM: its
	// nearest center (lat 47.0) belongs to the absent N46 tile.
	if got, err := repo.QueryPoint(context.Background(), "dem", "elevation", wgs84c(10.2, 47.1)); err != nil || len(got) != 0 {
		t.Errorf("rim toward an absent tile: QueryPoint = (%+v,%v), want no feature", got, err)
	}
	if covered, err := repo.CoverageAt("dem", "elevation", wgs84c(10.2, 47.1)); err != nil || covered {
		t.Errorf("rim toward an absent tile: CoverageAt = (%v,%v), want false", covered, err)
	}
}

// TestTiledPixelIsPointNeighborEdgeCases covers the two rims the direction of exit
// alone gets wrong.
//
// Mixed resolution: Copernicus widens the longitude spacing at 50°/60°/70° N, so a
// coarser tile's rim ends short of the finer tile's below. A point can then leave
// the coarse tile to the south-east and still belong to the tile straight south.
// Here N48_E010 has 0.5° columns (rim to 10.75), N47_E010 0.25° (rim to 10.875).
//
// Antimeridian: E179's east rim continues as W180's west rim, at lon -180.
func TestTiledPixelIsPointNeighborEdgeCases(t *testing.T) {
	dir := t.TempDir()
	// Tags: N47_E010=1, N47_E011=3, coarse N48_E010=4, N47_E179=5, N47_W180=6.
	zipPath := buildTiledBundleFrom(t, dir, "dem", tiledManifest, map[string]string{
		"N47_E010.tif": "testdata/point-n47-e010.cog.tif",
		"N47_E011.tif": "testdata/point-n47-e011.cog.tif",
		"N48_E010.tif": "testdata/point-n48-e010-coarse.cog.tif",
		"N47_E179.tif": "testdata/point-n47-e179.cog.tif",
		"N47_W180.tif": "testdata/point-n47-w180.cog.tif",
	})

	repo := NewRepository(t.TempDir())
	t.Cleanup(func() { _ = repo.Close(context.Background(), "dem") })
	if _, err := repo.Open(context.Background(), zipPath); err != nil {
		t.Fatalf("Open: %v", err)
	}

	cases := []struct {
		name     string
		lon, lat float64
		want     float64
	}{
		{"exits the coarse tile SE, held by the tile straight south", 10.8, 48.1, 103},
		{"E179's east rim → W180's west column", 179.9, 47.5, 620},
		{"W180's west rim from the other side", -179.95, 47.5, 620},
		{"exact +180° is the same meridian as -180°", 180, 47.5, 620},
	}
	for _, c := range cases {
		got, err := repo.QueryPoint(context.Background(), "dem", "elevation", wgs84c(c.lon, c.lat))
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if len(got) != 1 || got[0].Properties["meters"] != c.want {
			t.Errorf("%s: QueryPoint(%g,%g) = %+v, want meters %g", c.name, c.lon, c.lat, got, c.want)
		}
		if covered, err := repo.CoverageAt("dem", "elevation", wgs84c(c.lon, c.lat)); err != nil || !covered {
			t.Errorf("%s: CoverageAt(%g,%g) = (%v,%v), want true", c.name, c.lon, c.lat, covered, err)
		}
	}
}

// buildTiledBundleFrom is buildTiledBundle with a distinct COG per tile, for
// tests where it matters which tile a point was routed to.
func buildTiledBundleFrom(t *testing.T, dir, id, manifestYAML string, tiles map[string]string) string {
	t.Helper()
	zipPath := filepath.Join(dir, id+".zip")
	zf, err := os.Create(zipPath)
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = zf.Close() }()
	zw := zip.NewWriter(zf)
	write := func(name string, data []byte) {
		w, werr := zw.Create(name)
		if werr != nil {
			t.Fatal(werr)
		}
		if _, werr := w.Write(data); werr != nil {
			t.Fatal(werr)
		}
	}
	write(manifestName, []byte(manifestYAML))
	for name, src := range tiles {
		data, err := os.ReadFile(src)
		if err != nil {
			t.Fatalf("read tile fixture %s: %v", src, err)
		}
		write("tiles/"+name, data)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return zipPath
}

// TestTileBlockCacheReuse verifies that a cluster of nearby samples (as a
// gazetteer request takes: elevation + a 3×3 exposure window) decodes the
// covering block ONCE through the repository's block cache. This guards the fix
// for the ~1 s gazetteer enrichment, where 10 DEM samples decoded the block 10
// times.
func TestTileBlockCacheReuse(t *testing.T) {
	dir := t.TempDir()
	zipPath := buildTiledBundle(t, dir, "dem", tiledManifest, []string{"N20_E020.tif"})
	repo := NewRepository(t.TempDir())
	t.Cleanup(func() { _ = repo.Close(context.Background(), "dem") })
	if _, err := repo.Open(context.Background(), zipPath); err != nil {
		t.Fatalf("Open: %v", err)
	}

	before := repo.blocks.Stats()
	const step = 0.01 // well below the fixture's 1.40625° pixel, so all nine share a block
	for dLat := -1.0; dLat <= 1; dLat++ {
		for dLon := -1.0; dLon <= 1; dLon++ {
			got, err := repo.QueryPoint(context.Background(), "dem", "elevation", wgs84c(20.5+dLon*step, 20.5+dLat*step))
			if err != nil {
				t.Fatalf("QueryPoint: %v", err)
			}
			if len(got) != 1 || got[0].Properties["meters"] != 100.0 {
				t.Fatalf("QueryPoint = %+v, want meters 100", got)
			}
		}
	}
	after := repo.blocks.Stats()
	if misses := after.Misses - before.Misses; misses != 1 {
		t.Errorf("9 clustered samples caused %d block decodes, want 1 (cache reuse)", misses)
	}
}

// wgs84c is a WGS84 coordinate helper for raster tests.
func wgs84c(lon, lat float64) domain.Coordinate {
	return domain.Coordinate{X: lon, Y: lat, SRID: domain.SRIDWGS84}
}

// TestTiledConcurrentQueries fans out concurrent QueryPoints across more tiles
// than the open-handle cache can hold, so eviction races reads. With the tile
// LRU's refcount + per-tile lock, this must be race-free (run under -race) and
// never read a closed/wrong handle. All four cells sample the fixture's west
// square (value 100).
func TestTiledConcurrentQueries(t *testing.T) {
	dir := t.TempDir()
	// Two distinct present cells with known, DIFFERENT fixture values: the west
	// square (100) at N20_E020 and the east square (200) at N20_E080. Distinct
	// values mean a wrong-tile read (use-after-close / fd reuse) shows up as a
	// value mismatch, not just a race-detector hit.
	zipPath := buildTiledBundle(t, dir, "dem", tiledManifest, []string{"N20_E020.tif", "N20_E080.tif"})

	repo := NewRepository(t.TempDir())
	repo.SetTileCacheSize(1) // 1 < 2 tiles → eviction races reads under load
	t.Cleanup(func() { _ = repo.Close(context.Background(), "dem") })
	if _, err := repo.Open(context.Background(), zipPath); err != nil {
		t.Fatalf("Open: %v", err)
	}

	type want struct {
		p domain.Coordinate
		m float64
	}
	cases := []want{{wgs84c(20.5, 20.5), 100}, {wgs84c(80.5, 20.5), 200}}
	for _, c := range cases { // sequential sanity
		feats, err := repo.QueryPoint(context.Background(), "dem", "elevation", c.p)
		if err != nil || len(feats) != 1 || feats[0].Properties["meters"] != c.m {
			t.Fatalf("sequential %v: feats=%+v err=%v (want %v)", c.p, feats, err, c.m)
		}
	}

	var wg sync.WaitGroup
	errCh := make(chan error, 400)
	for i := 0; i < 400; i++ {
		wg.Add(1)
		go func(c want) {
			defer wg.Done()
			feats, err := repo.QueryPoint(context.Background(), "dem", "elevation", c.p)
			if err != nil {
				errCh <- err
				return
			}
			if len(feats) != 1 || feats[0].Properties["meters"] != c.m {
				errCh <- fmt.Errorf("point %v got %+v, want meters %v", c.p, feats, c.m)
			}
		}(cases[i%len(cases)])
	}
	wg.Wait()
	close(errCh)
	for err := range errCh {
		t.Error(err)
	}
}

// TestCoverageRejectsSubPixelSliverOutsideEdges pins the west/north edge case.
//
// gocog's PixelFromPoint used to cast to int, which truncates TOWARD ZERO: a point just
// west of the raster (or just north of it) computed a small negative pixel and
// truncated to 0, landing inside the image. The bounds check `px < 0` then could
// not reject it, so a sub-pixel sliver read as covered — while the east and south
// edges rejected correctly, making the bug asymmetric and easy to miss. That
// directly defeats the point of CoverageAt, whose whole job is to be honest at
// the coverage boundary.
func TestCoverageRejectsSubPixelSliverOutsideEdges(t *testing.T) {
	repo, _ := openBundleForTest(t, continuousManifest)

	// The fixture spans the globe: -180..180 / -90..90 at 1.40625°/px. A point a
	// fraction of a pixel outside the west or north edge is outside the footprint.
	for _, tc := range []struct {
		name     string
		lon, lat float64
	}{
		{"just west of the western edge", -180.2, 0},
		{"just north of the northern edge", 0, 90.2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			covered, err := repo.CoverageAt("regions", "main", wgs84c(tc.lon, tc.lat))
			if err != nil {
				t.Fatalf("CoverageAt: %v", err)
			}
			if covered {
				t.Error("reported as covered, but the point is outside the raster")
			}
			got, err := repo.QueryPoint(context.Background(), "regions", "main", wgs84c(tc.lon, tc.lat))
			if err != nil {
				t.Fatalf("QueryPoint: %v", err)
			}
			if len(got) != 0 {
				t.Errorf("QueryPoint returned %+v for an out-of-footprint point", got)
			}
		})
	}
}
