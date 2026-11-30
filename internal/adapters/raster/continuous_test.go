package raster

import (
	"testing"

	"github.com/jobrunner/geotiff"
)

// TestIsNumericDataType ensures complex and unknown types are rejected for
// continuous layers while all integer and float types are accepted.
func TestIsNumericDataType(t *testing.T) {
	numeric := []geotiff.DataType{
		geotiff.Uint8, geotiff.Int8, geotiff.Uint16, geotiff.Int16,
		geotiff.Uint32, geotiff.Int32, geotiff.Uint64, geotiff.Int64,
		geotiff.Float32, geotiff.Float64,
	}
	for _, dt := range numeric {
		if !isNumericDataType(dt) {
			t.Errorf("data type %s should be numeric", dt)
		}
	}
	nonNumeric := []geotiff.DataType{geotiff.Unknown, geotiff.CInt16, geotiff.CInt32, geotiff.CFloat32, geotiff.CFloat64}
	for _, dt := range nonNumeric {
		if isNumericDataType(dt) {
			t.Errorf("data type %s should not be numeric", dt)
		}
	}
}
