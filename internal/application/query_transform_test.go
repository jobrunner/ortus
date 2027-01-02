package application

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"testing"

	"github.com/jobrunner/ortus/internal/domain"
	"github.com/jobrunner/ortus/internal/ports/output"
)

// mixedSRIDRegistry builds a registry with a WGS84 source ("wgs") and an
// ETRS89/UTM source ("utm"), so a query hits one layer that needs no transform
// and one that does — the shape where a failing transformer used to yield a
// plausible-looking but incomplete answer.
func mixedSRIDRegistry() *SourceRegistry {
	registry := newTestRegistry()
	layers := map[string][]domain.Layer{
		"wgs": {{Name: "layer1", SRID: domain.SRIDWGS84, HasIndex: true}},
		"utm": {{Name: "layer1", SRID: 25832, HasIndex: true}},
	}
	repo := &mockRepository{
		packages: map[string]*domain.Source{
			"wgs": {ID: "wgs", Layers: layers["wgs"]},
			"utm": {ID: "utm", Layers: layers["utm"]},
		},
		features: map[string][]domain.Feature{
			"wgs:layer1": {{ID: 1, LayerName: "layer1"}},
			"utm:layer1": {{ID: 2, LayerName: "layer1"}},
		},
	}
	registry.mu.Lock()
	for id, ls := range layers {
		registry.sources[id] = &sourceEntry{
			Source: &domain.Source{ID: id, Indexed: true, Layers: ls},
			Repo:   repo,
			Status: domain.StatusReady,
		}
	}
	registry.mu.Unlock()
	return registry
}

func newQueryServiceWithTransformer(registry *SourceRegistry, tr output.CoordinateTransformer) *QueryService {
	logger := slog.New(slog.NewTextHandler(os.Stderr, &slog.HandlerOptions{Level: slog.LevelError}))
	return NewQueryService(registry, tr, testMeter(), output.NoOpTracer{}, logger, QueryServiceConfig{MaxFeatures: 100})
}

// TestQueryPointTransformFailurePropagates: a broken transformer is a server
// fault. It must surface as ErrTransformFailed instead of silently dropping
// every layer whose SRID differs and answering with the rest.
func TestQueryPointTransformFailurePropagates(t *testing.T) {
	svc := newQueryServiceWithTransformer(mixedSRIDRegistry(), &mockTransformer{shouldFail: true})

	resp, err := svc.QueryPoint(context.Background(), domain.QueryRequest{Coordinate: domain.NewWGS84Coordinate(8.68, 50.1)})
	if !errors.Is(err, domain.ErrTransformFailed) {
		t.Fatalf("err = %v (resp %+v), want ErrTransformFailed", err, resp)
	}
}

func TestQueryPointTransformsAcrossSRIDs(t *testing.T) {
	svc := newQueryServiceWithTransformer(mixedSRIDRegistry(), &mockTransformer{})

	resp, err := svc.QueryPoint(context.Background(), domain.QueryRequest{Coordinate: domain.NewWGS84Coordinate(8.68, 50.1)})
	if err != nil {
		t.Fatalf("QueryPoint: %v", err)
	}
	if len(resp.Results) != 2 {
		t.Fatalf("want results from both sources, got %+v", resp.Results)
	}
}

func TestQueryBatchTransformFailurePropagates(t *testing.T) {
	svc := newQueryServiceWithTransformer(mixedSRIDRegistry(), &mockTransformer{shouldFail: true})

	out, err := svc.QueryBatch(context.Background(), batchCoords(), nil, nil)
	if !errors.Is(err, domain.ErrTransformFailed) {
		t.Fatalf("err = %v (out %v), want ErrTransformFailed", err, out)
	}
}

// knownSRIDs is a transformer that supports only the listed SRIDs, like the real
// one does with spatial_ref_sys.
type knownSRIDs map[int]bool

func (k knownSRIDs) Transform(_ context.Context, coord domain.Coordinate, targetSRID int) (domain.Coordinate, error) {
	if !k[coord.SRID] || !k[targetSRID] {
		return domain.Coordinate{}, fmt.Errorf("unknown SRID in EPSG:%d -> EPSG:%d", coord.SRID, targetSRID)
	}
	coord.SRID = targetSRID
	return coord, nil
}
func (k knownSRIDs) IsSupported(from, to int) bool { return k[from] && k[to] }

// TestQueryPointUnknownSRIDIsInvalidInput: an SRID the transformer doesn't know
// is rejected as invalid input before any source is queried — never reported as
// ErrTransformFailed, which marks a server fault. This is the path MCP takes.
func TestQueryPointUnknownSRIDIsInvalidInput(t *testing.T) {
	svc := newQueryServiceWithTransformer(mixedSRIDRegistry(), knownSRIDs{domain.SRIDWGS84: true, 25832: true})

	_, err := svc.QueryPoint(context.Background(), domain.QueryRequest{
		Coordinate: domain.Coordinate{X: 477114, Y: 5549798, SRID: 999999},
	})
	var invalid *domain.ValidationError
	if !errors.As(err, &invalid) || invalid.Field != "srid" {
		t.Fatalf("err = %v, want a srid ValidationError", err)
	}
	if errors.Is(err, domain.ErrTransformFailed) {
		t.Fatalf("err = %v, an unknown client SRID must not count as a transform failure", err)
	}

	resp, err := svc.QueryPoint(context.Background(), domain.QueryRequest{
		Coordinate: domain.Coordinate{X: 477114, Y: 5549798, SRID: 25832},
	})
	if err != nil || len(resp.Results) != 2 {
		t.Fatalf("known SRID: err = %v, resp %+v; want both sources", err, resp)
	}
}

// TestQueryPointSRIDZeroIsWGS84: srid=0 is accepted as "WGS84 implied", so it
// must be queried as WGS84 — not handed to the transformer as EPSG:0, which
// would fail and turn an accepted input into a 500.
func TestQueryPointSRIDZeroIsWGS84(t *testing.T) {
	svc := newQueryServiceWithTransformer(mixedSRIDRegistry(), knownSRIDs{domain.SRIDWGS84: true, 25832: true})

	resp, err := svc.QueryPoint(context.Background(), domain.QueryRequest{
		Coordinate: domain.Coordinate{X: 8.68, Y: 50.1, SRID: 0},
	})
	if err != nil || len(resp.Results) != 2 {
		t.Fatalf("srid 0: err = %v, resp %+v; want both sources", err, resp)
	}
}

// countingTransformer records every Transform call by target SRID and by exact
// input, and honors the context like the real transformer does. afterCall, when
// set, runs after each successful call. Results are distinguishable per target
// (see fakeProjection), so a test can tell a projected coordinate from the input.
type countingTransformer struct {
	calls     map[int]int
	byInput   map[transformKey]int
	afterCall func()
}

func (c *countingTransformer) Transform(ctx context.Context, coord domain.Coordinate, targetSRID int) (domain.Coordinate, error) {
	if err := ctx.Err(); err != nil {
		return domain.Coordinate{}, err
	}
	if c.calls == nil {
		c.calls = map[int]int{}
		c.byInput = map[transformKey]int{}
	}
	c.calls[targetSRID]++
	c.byInput[transformKey{coord: coord, to: targetSRID}]++
	if c.afterCall != nil {
		c.afterCall()
	}
	return fakeProjection(coord, targetSRID), nil
}

// fakeProjection is countingTransformer's deterministic stand-in for a real
// reprojection: shifted by the target SRID, so every target yields distinct X/Y.
func fakeProjection(coord domain.Coordinate, targetSRID int) domain.Coordinate {
	return domain.Coordinate{X: coord.X + float64(targetSRID), Y: coord.Y - float64(targetSRID), Z: coord.Z, SRID: targetSRID}
}

func (c *countingTransformer) IsSupported(_, _ int) bool { return true }

func (c *countingTransformer) total() int {
	n := 0
	for _, v := range c.calls {
		n += v
	}
	return n
}

// sharedSRIDRegistry builds four layers across three sources that share two
// foreign SRIDs (4326 twice in one source plus once in another, 3035 once) —
// the shape of the production source set, where one request used to repeat the
// identical reprojection for every layer.
func sharedSRIDRegistry() *SourceRegistry {
	registry, _ := sharedSRIDRegistryWithRepo()
	return registry
}

// sharedSRIDRegistryWithRepo is sharedSRIDRegistry that also returns its
// repository, recording the coordinate every layer is queried with.
func sharedSRIDRegistryWithRepo() (*SourceRegistry, *mockRepository) {
	registry := newTestRegistry()
	layers := map[string][]domain.Layer{
		"a": {{Name: "l1", SRID: domain.SRIDWGS84, HasIndex: true}, {Name: "l2", SRID: domain.SRIDWGS84, HasIndex: true}},
		"b": {{Name: "l1", SRID: domain.SRIDWGS84, HasIndex: true}},
		"c": {{Name: "l1", SRID: 3035, HasIndex: true}},
	}
	repo := &mockRepository{
		packages: map[string]*domain.Source{},
		features: map[string][]domain.Feature{},
		seen:     map[string][]domain.Coordinate{},
	}
	registry.mu.Lock()
	for id, ls := range layers {
		repo.packages[id] = &domain.Source{ID: id, Layers: ls}
		for _, l := range ls {
			repo.features[id+":"+l.Name] = []domain.Feature{{ID: 1, LayerName: l.Name}}
		}
		registry.sources[id] = &sourceEntry{
			Source: &domain.Source{ID: id, Indexed: true, Layers: ls},
			Repo:   repo,
			Status: domain.StatusReady,
		}
	}
	registry.mu.Unlock()
	return registry, repo
}

// TestQueryPointTransformsOncePerTargetSRID: every layer in the same SRID needs
// the identical reprojection, so a request transforms once per distinct target
// SRID — not once per layer. Under load each redundant call queued for one of
// the transformer's few pooled connections.
func TestQueryPointTransformsOncePerTargetSRID(t *testing.T) {
	tr := &countingTransformer{}
	svc := newQueryServiceWithTransformer(sharedSRIDRegistry(), tr)

	resp, err := svc.QueryPoint(context.Background(), domain.QueryRequest{
		Coordinate: domain.Coordinate{X: 477114, Y: 5549798, SRID: 25832},
	})
	if err != nil {
		t.Fatalf("QueryPoint: %v", err)
	}
	if resp.TotalFeatures != 4 {
		t.Fatalf("TotalFeatures = %d, want 4 (every layer still queried)", resp.TotalFeatures)
	}
	if tr.calls[domain.SRIDWGS84] != 1 || tr.calls[3035] != 1 || tr.total() != 2 {
		t.Fatalf("transform calls = %v, want one per target SRID", tr.calls)
	}
}

// TestQueryPointInSourceTransformsOncePerTargetSRID: the single-source entry
// point shares the reprojection across that source's layers as well.
func TestQueryPointInSourceTransformsOncePerTargetSRID(t *testing.T) {
	tr := &countingTransformer{}
	svc := newQueryServiceWithTransformer(sharedSRIDRegistry(), tr)

	if _, err := svc.QueryPointInSource(context.Background(), "a", domain.QueryRequest{
		Coordinate: domain.Coordinate{X: 477114, Y: 5549798, SRID: 25832},
	}); err != nil {
		t.Fatalf("QueryPointInSource: %v", err)
	}
	if tr.total() != 1 {
		t.Fatalf("transform calls = %v, want 1", tr.calls)
	}
}

// TestQueryBatchTransformsOncePerPointAndTargetSRID: the batch path reprojects
// each distinct point once per target SRID, however many layers share it. The
// points differ in one component each (X, Y, height, input SRID), so a memo key
// that ignored any of them would merge two and show up as a missing call; the
// duplicate must still get its own response, in input order.
func TestQueryBatchTransformsOncePerPointAndTargetSRID(t *testing.T) {
	tr := &countingTransformer{}
	svc := newQueryServiceWithTransformer(sharedSRIDRegistry(), tr)
	base := domain.Coordinate{X: 477114, Y: 5549798, SRID: 25832}
	coords := []domain.Coordinate{
		base,
		{X: 478000, Y: base.Y, SRID: base.SRID},  // X differs
		{X: base.X, Y: 5550000, SRID: base.SRID}, // Y differs
		{X: base.X, Y: base.Y, Z: 300, SRID: base.SRID}, // height differs
		{X: base.X, Y: base.Y, SRID: 32632},             // input SRID differs
		base,                                            // duplicate
	}

	out, err := svc.QueryBatch(context.Background(), coords, nil, nil)
	if err != nil {
		t.Fatalf("QueryBatch: %v", err)
	}
	if len(out) != len(coords) {
		t.Fatalf("got %d responses, want %d", len(out), len(coords))
	}
	for i, r := range out {
		if r.Coordinate != coords[i] {
			t.Fatalf("response %d echoes %+v, want %+v (input order)", i, r.Coordinate, coords[i])
		}
		if r.TotalFeatures != 4 {
			t.Fatalf("point %d: TotalFeatures = %d, want 4", i, r.TotalFeatures)
		}
	}
	// 5 distinct points × 2 target SRIDs, each exactly once.
	if tr.calls[domain.SRIDWGS84] != 5 || tr.calls[3035] != 5 || len(tr.byInput) != 10 {
		t.Fatalf("transform calls = %v (%d distinct), want 5 per target SRID", tr.calls, len(tr.byInput))
	}
	for k, n := range tr.byInput {
		if n != 1 {
			t.Fatalf("%+v transformed %d times, want once", k, n)
		}
	}
}

// TestQueryPointMemoHonorsExpiredContext: once the query context has expired,
// a memoized projection must not be served — the transformer's context check
// has to run, so the request fails with the context error (504 for a deadline)
// instead of answering the remaining layers as if nothing happened.
func TestQueryPointMemoHonorsExpiredContext(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	tr := &countingTransformer{afterCall: cancel} // expires right after the first transform

	svc := newQueryServiceWithTransformer(sharedSRIDRegistry(), tr)
	_, err := svc.QueryPointInSource(ctx, "a", domain.QueryRequest{
		Coordinate: domain.Coordinate{X: 477114, Y: 5549798, SRID: 25832},
	})
	if !errors.Is(err, context.Canceled) || !errors.Is(err, domain.ErrTransformFailed) {
		t.Fatalf("err = %v, want the context error surfaced as ErrTransformFailed", err)
	}
}

// layerSRIDs maps each "source:layer" of sharedSRIDRegistry to its SRID.
var layerSRIDs = map[string]int{"a:l1": domain.SRIDWGS84, "a:l2": domain.SRIDWGS84, "b:l1": domain.SRIDWGS84, "c:l1": 3035}

// TestQueryPointMemoHitPassesProjection: a layer served from the memo must be
// queried with the projected coordinate and the target SRID — not the original
// input — exactly like the layer that triggered the transform.
func TestQueryPointMemoHitPassesProjection(t *testing.T) {
	registry, repo := sharedSRIDRegistryWithRepo()
	svc := newQueryServiceWithTransformer(registry, &countingTransformer{})
	in := domain.Coordinate{X: 477114, Y: 5549798, SRID: 25832}

	if _, err := svc.QueryPoint(context.Background(), domain.QueryRequest{Coordinate: in}); err != nil {
		t.Fatalf("QueryPoint: %v", err)
	}
	for key, srid := range layerSRIDs {
		want := fakeProjection(in, srid)
		if got := repo.seen[key]; len(got) != 1 || got[0] != want {
			t.Fatalf("%s queried with %+v, want [%+v]", key, got, want)
		}
	}
}

// TestQueryBatchMemoHitPassesProjection: the same for the batch path, where the
// memo is shared across points as well — each layer must receive every point's
// own projection, in input order, duplicates included.
func TestQueryBatchMemoHitPassesProjection(t *testing.T) {
	registry, repo := sharedSRIDRegistryWithRepo()
	svc := newQueryServiceWithTransformer(registry, &countingTransformer{})
	coords := []domain.Coordinate{
		{X: 477114, Y: 5549798, SRID: 25832},
		{X: 478000, Y: 5550000, SRID: 25832},
		{X: 477114, Y: 5549798, SRID: 25832},
	}

	if _, err := svc.QueryBatch(context.Background(), coords, nil, nil); err != nil {
		t.Fatalf("QueryBatch: %v", err)
	}
	for key, srid := range layerSRIDs {
		got := repo.seen[key]
		if len(got) != len(coords) {
			t.Fatalf("%s queried %d times, want %d", key, len(got), len(coords))
		}
		for i, c := range coords {
			if want := fakeProjection(c, srid); got[i] != want {
				t.Fatalf("%s point %d queried with %+v, want %+v", key, i, got[i], want)
			}
		}
	}
}
