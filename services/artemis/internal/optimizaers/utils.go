package optimizaers

import (
	"maps"
)

// getParameterGrid produces all cartesian products of the given parameter grid.
func getParameterGrid(grid map[string][]any) []map[string]any {
	keys := make([]string, 0, len(grid))
	for k := range grid {
		keys = append(keys, k)
	}

	var helper func(int, map[string]any)
	results := []map[string]any{}

	helper = func(depth int, current map[string]any) {
		if depth == len(keys) {
			// copy to avoid reference issues
			combination := make(map[string]any)
			maps.Copy(combination, current)
			results = append(results, combination)
			return
		}

		key := keys[depth]
		for _, val := range grid[key] {
			current[key] = val
			helper(depth+1, current)
		}
	}

	helper(0, map[string]any{})
	return results
}
