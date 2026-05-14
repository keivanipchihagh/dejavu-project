package optimizers

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"google.golang.org/protobuf/types/known/structpb"
)

// numberedGrid produces N parameter structs each carrying a unique "i"
// field so tests can spot which entries survived sampling.
func numberedGrid(n int) []*structpb.Struct {
	out := make([]*structpb.Struct, n)
	for i := range out {
		out[i] = &structpb.Struct{Fields: map[string]*structpb.Value{
			"i": structpb.NewNumberValue(float64(i)),
		}}
	}
	return out
}

func TestSampleGrid_FullRateReturnsAllEntries(t *testing.T) {
	in := numberedGrid(10)
	got := SampleGrid(in, 1.0)
	assert.Len(t, got, 10, "rate=1 must keep every combo")

	seen := map[float64]bool{}
	for _, s := range got {
		seen[s.Fields["i"].GetNumberValue()] = true
	}
	assert.Len(t, seen, 10, "every input combo must be present (just possibly reordered)")
}

func TestSampleGrid_HalfRateReturnsCeilHalf(t *testing.T) {
	in := numberedGrid(10)
	got := SampleGrid(in, 0.5)
	assert.Len(t, got, 5, "rate=0.5 over 10 → 5 combos")
}

func TestSampleGrid_CeilingRoundsUp(t *testing.T) {
	// rate=0.5 over 3 → ceil(1.5) = 2
	in := numberedGrid(3)
	got := SampleGrid(in, 0.5)
	assert.Len(t, got, 2)
}

func TestSampleGrid_TinyRateStillReturnsAtLeastOne(t *testing.T) {
	in := numberedGrid(100)
	got := SampleGrid(in, 0.001)
	assert.Len(t, got, 1, "rate > 0 must yield at least one combo")
}

func TestSampleGrid_InvalidRateFallsBackToOne(t *testing.T) {
	in := numberedGrid(5)
	for _, r := range []float64{0, -1, 2.0} {
		got := SampleGrid(in, r)
		assert.Lenf(t, got, 5, "rate=%v should fall back to full grid", r)
	}
}

func TestSampleGrid_EmptyInputReturnsEmpty(t *testing.T) {
	got := SampleGrid(nil, 0.5)
	assert.Empty(t, got)
}

func TestSampleGrid_DoesNotMutateInput(t *testing.T) {
	in := numberedGrid(20)
	// snapshot the original order by reading the "i" field of each
	// entry by index.
	want := make([]float64, len(in))
	for idx, s := range in {
		want[idx] = s.Fields["i"].GetNumberValue()
	}
	_ = SampleGrid(in, 0.5)
	for idx, s := range in {
		assert.Equalf(t, want[idx], s.Fields["i"].GetNumberValue(),
			"input slice must not be reordered at index %d", idx)
	}
}

func TestSampleGrid_SampledCombosAreUnique(t *testing.T) {
	// Picking 50 of 100 should never return the same combo twice. This
	// guards the Fisher-Yates loop against accidental replacement.
	in := numberedGrid(100)
	got := SampleGrid(in, 0.5)
	seen := map[float64]bool{}
	for _, s := range got {
		v := s.Fields["i"].GetNumberValue()
		assert.Falsef(t, seen[v], "combo %v sampled twice", v)
		seen[v] = true
	}
}
