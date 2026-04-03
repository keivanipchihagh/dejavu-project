package optimizers

import (
	"maps"

	"google.golang.org/protobuf/types/known/structpb"
)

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
