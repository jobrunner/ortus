package application

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"slices"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/metric"
	"go.opentelemetry.io/otel/metric/noop"

	"github.com/jobrunner/ortus/internal/domain"
	"github.com/jobrunner/ortus/internal/ports/output"
)

// sourceQuerier is the minimal registry surface the query service needs —
// declared here (consumer side) so the service depends on an interface, not the
// concrete *SourceRegistry. *SourceRegistry satisfies it.
type sourceQuerier interface {
	ReadySourceIDs() []string
	GetSource(ctx context.Context, id string) (*domain.Source, error)
	Query(ctx context.Context, sourceID, layer string, coord domain.Coordinate) ([]domain.Feature, error)
	// QueryPoints resolves many coordinates against one layer at once (set-based
	// when the adapter supports it, else a per-point loop), one result slice per
	// input coordinate in order.
	QueryPoints(ctx context.Context, sourceID, layer string, coords []domain.Coordinate) ([][]domain.Feature, error)
	// ReadFeature loads one feature by fid with its complete outline;
	// domain.ErrUnsupported when the source's adapter has no features to address.
	ReadFeature(ctx context.Context, sourceID, layer string, fid int64) (domain.Feature, error)
}

// QueryService handles point queries across registered sources.
type QueryService struct {
	registry      sourceQuerier
	transformer   output.CoordinateTransformer
	projector     output.GeometryProjector // nil when the transformer can't project geometries
	tracer        output.Tracer
	queryCount    metric.Int64Counter
	queryDuration metric.Float64Histogram
	logger        *slog.Logger
	maxFeatures   int
	queryTimeout  time.Duration
}

// QueryServiceConfig holds configuration for the query service.
type QueryServiceConfig struct {
	MaxFeatures  int
	QueryTimeout time.Duration // per-query deadline; 0 disables
}

// NewQueryService creates a new query service. The meter is used directly
// to define query-level instruments — no MetricsCollector indirection. Pass
// noop.NewMeterProvider().Meter("test") to disable metrics in tests.
func NewQueryService(
	registry sourceQuerier,
	transformer output.CoordinateTransformer,
	meter metric.Meter,
	tracer output.Tracer,
	logger *slog.Logger,
	cfg QueryServiceConfig,
) *QueryService {
	if cfg.MaxFeatures == 0 {
		cfg.MaxFeatures = 1000
	}
	if tracer == nil {
		tracer = output.NoOpTracer{}
	}
	if meter == nil {
		meter = noop.NewMeterProvider().Meter("ortus/application")
	}

	queryCount, _ := meter.Int64Counter(
		"ortus.queries",
		metric.WithDescription("Total number of point queries"),
	)
	queryDuration, _ := meter.Float64Histogram(
		"ortus.query.duration",
		metric.WithDescription("Query duration in seconds"),
		metric.WithUnit("s"),
	)

	// Projecting whole geometries is an extra capability of the transformer
	// (the SpatiaLite one has it); without it FeatureGeometry is unsupported.
	projector, _ := transformer.(output.GeometryProjector)

	return &QueryService{
		registry:      registry,
		transformer:   transformer,
		projector:     projector,
		tracer:        tracer,
		queryCount:    queryCount,
		queryDuration: queryDuration,
		logger:        logger,
		maxFeatures:   cfg.MaxFeatures,
		queryTimeout:  cfg.QueryTimeout,
	}
}

// QueryPoint performs a point query across all registered GeoPackages.
func (s *QueryService) QueryPoint(ctx context.Context, req domain.QueryRequest) (*domain.QueryResponse, error) {
	start := time.Now()

	// Enforce the configured per-query deadline so an expensive or hung adapter
	// query can't pin a goroutine/connection indefinitely. Respect a caller's
	// existing deadline if it already set one.
	if s.queryTimeout > 0 {
		if _, hasDeadline := ctx.Deadline(); !hasDeadline {
			var cancel context.CancelFunc
			ctx, cancel = context.WithTimeout(ctx, s.queryTimeout)
			defer cancel()
		}
	}

	ctx, span := s.tracer.Start(ctx, "QueryService.QueryPoint",
		output.WithAttributes(
			output.Float64("ortus.coordinate.x", req.Coordinate.X),
			output.Float64("ortus.coordinate.y", req.Coordinate.Y),
			output.Int("ortus.coordinate.srid", req.Coordinate.SRID),
			output.String("ortus.source.id", req.SourceID),
			output.Int("ortus.properties.count", len(req.Properties)),
		),
	)
	defer span.End()

	response := &domain.QueryResponse{
		Coordinate: req.Coordinate,
	}

	if err := s.validateQuery(req); err != nil {
		span.RecordError(err)
		span.SetStatus(output.StatusError, "invalid query")
		return nil, err
	}

	sourceIDs, err := s.selectSources(req.SourceID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(output.StatusError, "source not found")
		return nil, err
	}

	span.SetAttributes(output.Int("ortus.sources.queried", len(sourceIDs)))

	// One memo for the whole request: layers of different sources often share
	// an SRID, and each would otherwise repeat the identical reprojection.
	memo := transformMemo{}
	for _, sid := range sourceIDs {
		result, err := s.queryPointInSource(ctx, sid, req, memo)
		if errors.Is(err, domain.ErrTransformFailed) {
			// Not a per-source problem: the transformer is shared, so every other
			// source in a foreign SRID would be dropped as well. Answering with the
			// rest would look complete while it isn't — fail the query instead.
			span.RecordError(err)
			span.SetStatus(output.StatusError, "transform failed")
			return nil, err
		}
		if err != nil {
			s.logger.Warn("query failed for source", "source", sid, "error", err)
			s.queryCount.Add(ctx, 1, metric.WithAttributes(
				attribute.String("source_id", sid),
				attribute.String("status", "error"),
			))
			continue
		}

		if result.HasFeatures() {
			response.AddResult(*result)
		}
		s.queryCount.Add(ctx, 1, metric.WithAttributes(
			attribute.String("source_id", sid),
			attribute.String("status", "success"),
		))
	}

	response.ProcessingTime = time.Since(start)
	span.SetAttributes(
		output.Int("ortus.features.total", response.TotalFeatures),
		output.Float64("ortus.duration_ms", float64(response.ProcessingTime.Microseconds())/1000.0),
	)
	span.SetStatus(output.StatusOK, "")
	return response, nil
}

// validateQuery rejects a request before any source is queried: an invalid
// coordinate, or an SRID the transformer doesn't know (see checkSRID).
func (s *QueryService) validateQuery(req domain.QueryRequest) error {
	if err := req.Coordinate.Validate(); err != nil {
		return err
	}
	return s.checkSRID(req.Coordinate.SRID)
}

// checkSRID rejects a client SRID the transformer can't reproject. Without this
// check the first foreign-SRID layer would attempt the transform, fail inside
// SpatiaLite, and the bad input would come back as a server fault. 0 is the
// "WGS84 implied" default; without a transformer nothing can be checked (layers
// in another SRID are skipped, as before).
func (s *QueryService) checkSRID(srid int) error {
	if s.transformer == nil || srid == 0 || srid == domain.SRIDWGS84 ||
		s.transformer.IsSupported(srid, domain.SRIDWGS84) {
		return nil
	}
	return domain.UnknownSRIDError(srid)
}

// selectSources returns the ready sources a query runs against: all of them, or
// just sourceID — ErrSourceNotFound when that one isn't ready.
func (s *QueryService) selectSources(sourceID string) ([]string, error) {
	ready := s.registry.ReadySourceIDs()
	if sourceID == "" {
		return ready, nil
	}
	if slices.Contains(ready, sourceID) {
		return []string{sourceID}, nil
	}
	return nil, domain.ErrSourceNotFound
}

// QueryPointInSource performs a point query in a specific source.
func (s *QueryService) QueryPointInSource(ctx context.Context, sourceID string, req domain.QueryRequest) (*domain.QueryResult, error) {
	return s.queryPointInSource(ctx, sourceID, req, transformMemo{})
}

// queryPointInSource is QueryPointInSource with a caller-owned transform memo,
// so QueryPoint can share reprojections across all sources of one request.
func (s *QueryService) queryPointInSource(ctx context.Context, sourceID string, req domain.QueryRequest, memo transformMemo) (*domain.QueryResult, error) {
	start := time.Now()

	ctx, span := s.tracer.Start(ctx, "QueryService.QueryPointInSource",
		output.WithAttributes(
			output.String("ortus.source.id", sourceID),
		),
	)
	defer span.End()

	// Get source info
	pkg, err := s.registry.GetSource(ctx, sourceID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(output.StatusError, "get source")
		return nil, err
	}

	result := &domain.QueryResult{
		SourceID:   pkg.ID,
		SourceName: pkg.Name,
		Kind:       pkg.Kind,
		License:    pkg.License,
	}

	span.SetAttributes(
		output.String("ortus.source.name", pkg.Name),
		output.Int("ortus.layers.count", len(pkg.Layers)),
	)

	// Query each layer
	maxReached := false
	for _, layer := range pkg.Layers {
		reached, err := s.queryLayer(ctx, sourceID, &layer, &req, result, memo)
		if err != nil {
			span.RecordError(err)
			span.SetStatus(output.StatusError, "transform failed")
			return nil, err
		}
		if reached {
			maxReached = true
			break // max features reached
		}
	}

	result.QueryTime = time.Since(start)
	s.queryDuration.Record(ctx, result.QueryTime.Seconds(), metric.WithAttributes(
		attribute.String("source_id", sourceID),
	))

	span.SetAttributes(
		output.Int("ortus.features.count", result.FeatureCount()),
		output.Bool("ortus.max_features_reached", maxReached),
		output.Float64("ortus.duration_ms", float64(result.QueryTime.Microseconds())/1000.0),
	)
	span.SetStatus(output.StatusOK, "")

	return result, nil
}

// queryLayer queries a single layer and appends results. Returns true if max
// features reached. The only error it returns is a failed coordinate transform
// (ErrTransformFailed); adapter errors stay isolated to the layer.
func (s *QueryService) queryLayer(ctx context.Context, sourceID string, layer *domain.Layer, req *domain.QueryRequest, result *domain.QueryResult, memo transformMemo) (bool, error) {
	ctx, span := s.tracer.Start(ctx, "QueryService.queryLayer",
		output.WithAttributes(
			output.String("ortus.source.id", sourceID),
			output.String("ortus.layer.name", layer.Name),
			output.Int("ortus.layer.srid", layer.SRID),
			output.String("ortus.layer.geometry_type", layer.GeometryType),
		),
	)
	defer span.End()

	queryCoord, ok, err := s.transformCoordinate(ctx, req.Coordinate, layer, memo)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(output.StatusError, "transform failed")
		return false, err
	}
	if !ok {
		// No transformer is wired, so a layer in a foreign SRID can't be queried.
		span.AddEvent("layer skipped (coordinate not transformable)")
		return false, nil
	}

	features, err := s.registry.Query(ctx, sourceID, layer.Name, queryCoord)
	if err != nil {
		if isCanceled(err) {
			// Expected when the client aborts the request (e.g. the map UI
			// cancels the previous in-flight query) — not a server failure.
			s.logger.Debug("layer query canceled", "source", sourceID, "layer", layer.Name, "error", err)
			return false, nil
		}
		s.logger.Warn("layer query failed", "source", sourceID, "layer", layer.Name, "error", err)
		span.RecordError(err)
		span.SetStatus(output.StatusError, "layer query failed")
		return false, nil
	}

	if len(req.Properties) > 0 {
		features = s.filterProperties(features, req.Properties)
	}

	features, maxReached := s.applyMaxFeaturesLimit(features, result)
	result.Features = append(result.Features, features...)

	span.SetAttributes(
		output.Int("ortus.layer.features.count", len(features)),
		output.Bool("ortus.max_features_reached", maxReached),
	)
	return maxReached, nil
}

// transformMemo remembers the reprojections done within one request. Every
// layer in the same SRID needs the identical transformed coordinate; without
// the memo a query over 13 sources ran the same SpatiaLite transform up to 12
// times, and under load each call queued for one of the transformer's few
// pooled connections. Scoped to a single request and used sequentially, so it
// needs no locking. Failures are not cached: they abort the request anyway.
type transformMemo map[transformKey]domain.Coordinate

// transformKey holds the full (SRID-normalized) input coordinate, height
// included, so points differing in any component never share a result.
type transformKey struct {
	coord domain.Coordinate
	to    int
}

// transformCoordinate transforms the coordinate to the layer's SRID if needed,
// reusing a result already in memo. ok=false with a nil error means no
// transformer is wired, so the layer is skipped. A failed transform is returned
// as ErrTransformFailed (still matching context.Canceled / DeadlineExceeded
// when that was the cause): it is a server fault, and swallowing it turned a
// broken transformer into silently incomplete answers.
func (s *QueryService) transformCoordinate(ctx context.Context, coord domain.Coordinate, layer *domain.Layer, memo transformMemo) (domain.Coordinate, bool, error) {
	if coord.SRID == 0 {
		// 0 is the "WGS84 implied" default (see checkSRID); EPSG:0 itself is
		// not transformable.
		coord.SRID = domain.SRIDWGS84
	}
	if coord.SRID == layer.SRID {
		return coord, true, nil
	}

	if s.transformer == nil {
		s.logger.Debug("skipping layer due to SRID mismatch", "layer", layer.Name, "layer_srid", layer.SRID, "query_srid", coord.SRID)
		return coord, false, nil
	}

	// A hit is only served while the context is live: once query.timeout has
	// expired, the transformer's context check must still run so the request
	// fails with the deadline (504) instead of answering from the memo.
	key := transformKey{coord: coord, to: layer.SRID}
	if cached, ok := memo[key]; ok && ctx.Err() == nil {
		return cached, true, nil
	}

	ctx, span := s.tracer.Start(ctx, "QueryService.transformCoordinate",
		output.WithAttributes(
			output.Int("ortus.coordinate.from_srid", coord.SRID),
			output.Int("ortus.coordinate.to_srid", layer.SRID),
		),
	)
	defer span.End()

	transformed, err := s.transformer.Transform(ctx, coord, layer.SRID)
	if err != nil {
		if !isCanceled(err) {
			s.logger.Error("coordinate transformation failed", "from_srid", coord.SRID, "to_srid", layer.SRID, "error", err)
		}
		span.RecordError(err)
		span.SetStatus(output.StatusError, "transform failed")
		return coord, false, fmt.Errorf("%w: EPSG:%d -> EPSG:%d: %w", domain.ErrTransformFailed, coord.SRID, layer.SRID, err)
	}
	memo[key] = transformed
	return transformed, true, nil
}

// isCanceled reports whether err is a client-side context cancellation — an
// expected outcome when the caller aborts the request (e.g. the map UI cancels
// the previous in-flight query), not a failure worth warning about.
//
// context.DeadlineExceeded is deliberately NOT treated as expected: the server
// applies its own query.timeout via context.WithTimeout, so a deadline is a real
// "query too slow" signal that should keep warning.
func isCanceled(err error) bool {
	return errors.Is(err, context.Canceled)
}

// applyMaxFeaturesLimit limits features to not exceed maxFeatures. Returns true if limit reached.
func (s *QueryService) applyMaxFeaturesLimit(features []domain.Feature, result *domain.QueryResult) ([]domain.Feature, bool) {
	total := len(result.Features) + len(features)
	if total <= s.maxFeatures {
		return features, false
	}

	remaining := s.maxFeatures - len(result.Features)
	if remaining > 0 {
		return features[:remaining], true
	}
	return nil, true
}

// filterProperties filters feature properties to only include requested ones.
func (s *QueryService) filterProperties(features []domain.Feature, properties []string) []domain.Feature {
	propSet := make(map[string]bool, len(properties))
	for _, p := range properties {
		propSet[p] = true
	}

	for i := range features {
		filtered := make(map[string]interface{})
		for key, value := range features[i].Properties {
			if propSet[key] {
				filtered[key] = value
			}
		}
		features[i].Properties = filtered //#nosec G602 -- i is the loop index over features, always in range
	}

	return features
}
