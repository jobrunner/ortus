package raster

import (
	"context"
	"errors"
	"fmt"
	"math"

	"github.com/jobrunner/geotiff"
)

// defaultBlockCacheBytes bounds the decoded-block cache a Repository shares
// across all its datasets. A gazetteer request samples ~10 clustered DEM pixels
// (elevation plus a 3×3 exposure window) that almost always sit in one block, so
// the cache turns them into a single decode and keeps busy areas warm across
// requests. A Copernicus Int16 block of 256×256 decodes to 128 KiB, so this holds
// ~500 of them.
const defaultBlockCacheBytes = 64 << 20

// openDataset opens a GeoTIFF whose path was produced by safeJoin (so it is
// confined to the bundle dir) and checks that it is georeferenced: every lookup
// maps a coordinate to a pixel, which a raster without a geotransform cannot do.
func openDataset(path string, cache *geotiff.Cache) (*geotiff.Dataset, error) {
	ds, err := geotiff.OpenFile(path, geotiff.WithCache(cache))
	if err != nil {
		return nil, err
	}
	if _, ok := ds.GeoTransform(); !ok {
		_ = ds.Close()
		return nil, errors.New("raster has no geotransform")
	}
	return ds, nil
}

// checkContinuous validates that a dataset can be sampled as a continuous value:
// a real-valued numeric band. `what` labels the error (e.g. `layer "elevation"`).
func checkContinuous(ds *geotiff.Dataset, what string) error {
	if !isNumericDataType(ds.DataType()) {
		return fmt.Errorf("%s: value_type continuous requires a real-valued numeric band, got data type %s", what, ds.DataType())
	}
	return nil
}

// checkCategorical validates that a dataset's class codes survive the float64
// samples come back as. 64-bit integers do not: codes beyond 2^53 round to a
// neighboring integer, which the integer check at query time cannot detect, so
// the lookup would pick the wrong mapping entry. `what` labels the error.
func checkCategorical(ds *geotiff.Dataset, what string) error {
	switch dt := ds.DataType(); {
	case dt == geotiff.Int64 || dt == geotiff.Uint64:
		return fmt.Errorf("%s: categorical layers need class codes that fit in 32 bits, got data type %s", what, dt)
	case !isNumericDataType(dt):
		return fmt.Errorf("%s: categorical layers need a real-valued numeric band, got data type %s", what, dt)
	}
	return nil
}

// isNumericDataType reports whether samples of a data type are single real
// numbers. Complex types hold two values per sample, Unknown none.
func isNumericDataType(dt geotiff.DataType) bool {
	return dt != geotiff.Unknown && !dt.IsComplex()
}

// pixelOf returns the pixel holding the map coordinate (x, y), which may lie
// outside the raster. The geotransform already honors PixelIsPoint registration
// (the half-pixel shift GDAL applies), so a Copernicus tile's footprint extends
// half a pixel beyond its whole-degree cell.
//
// Columns count east from the west edge and rows south from the north edge, so
// a raster owns its west and north edges but not its east and south ones.
func pixelOf(ds *geotiff.Dataset, x, y float64) (px, py int) {
	col, row, _ := ds.ToPixel(x, y) // openDataset guarantees a geotransform
	return int(math.Floor(col)), int(math.Floor(row))
}

// inside reports whether pixel (px, py) lies within the raster.
func inside(ds *geotiff.Dataset, px, py int) bool {
	return px >= 0 && py >= 0 && px < ds.Width() && py < ds.Height()
}

// sampleBand returns the raw value of one band (0-based) at an in-range pixel.
// The value comes back regardless of the file's own nodata, mask or alpha: the
// bundle manifest's nodata is the only one ortus applies.
func sampleBand(ctx context.Context, ds *geotiff.Dataset, band, px, py int) (float64, error) {
	pv, err := ds.SamplePixel(ctx, px, py)
	if err != nil {
		return 0, err
	}
	if band >= len(pv.Values) {
		return 0, fmt.Errorf("pixel (%d,%d): no band %d", px, py, band+1)
	}
	return pv.Values[band], nil
}
