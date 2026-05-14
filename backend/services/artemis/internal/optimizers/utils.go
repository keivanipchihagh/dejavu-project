package optimizers

import (
	"maps"
	"math"
	"math/rand/v2"

	"google.golang.org/protobuf/types/known/structpb"
)

// SampleGrid returns a random subset of `grid` of size ceil(len(grid) * rate).
// rate is clamped to (0, 1]: 1 returns a shuffled-but-complete grid (no
// fewer combos than the input), values <= 0 or > 1 fall back to 1.
//
// Why shuffle even at rate=1: callers (notably random-search) want the
// evaluation order to vary so partial results aren't biased by the
// caller's grid-emission order. The handler caps rate at 1 already, so
// this path is the safe default.
//
// Why ceil and not floor: a 0.0001 rate on a 3-combo grid should still
// run at least 1 combo, not zero. Ceil guarantees the user gets *some*
// work back as long as rate > 0.
func SampleGrid(grid []*structpb.Struct, rate float64) []*structpb.Struct {
	if len(grid) == 0 {
		return grid
	}
	if rate <= 0 || rate > 1 {
		rate = 1
	}
	n := int(math.Ceil(float64(len(grid)) * rate))
	if n < 1 {
		n = 1
	}
	if n > len(grid) {
		n = len(grid)
	}
	// Fisher-Yates partial shuffle: only swap the first n positions so
	// we touch O(n) elements instead of O(len(grid)).
	out := make([]*structpb.Struct, len(grid))
	copy(out, grid)
	for i := 0; i < n; i++ {
		j := i + rand.IntN(len(out)-i)
		out[i], out[j] = out[j], out[i]
	}
	return out[:n]
}

// GetParametersGrid produces all cartesian products of the given parameter grid.
func GetParametersGrid(grid map[string]*structpb.ListValue) []*structpb.Struct {
	keys := make([]string, 0, len(grid))
	for k := range grid {
		keys = append(keys, k)
	}

	var helper func(int, map[string]*structpb.Value)
	results := []*structpb.Struct{}

	helper = func(depth int, current map[string]*structpb.Value) {
		if depth == len(keys) {
			// copy to avoid reference issues
			combination := &structpb.Struct{
				Fields: make(map[string]*structpb.Value),
			}
			maps.Copy(combination.Fields, current)
			results = append(results, combination)
			return
		}

		key := keys[depth]
		for _, val := range grid[key].AsSlice() {
			// Convert any to *structpb.Value
			if pbVal, ok := val.(*structpb.Value); ok {
				current[key] = pbVal
			} else {
				// Convert other types to structpb.Value
				pbVal, _ := structpb.NewValue(val)
				current[key] = pbVal
			}
			helper(depth+1, current)
		}
	}

	helper(0, make(map[string]*structpb.Value))
	return results
}
