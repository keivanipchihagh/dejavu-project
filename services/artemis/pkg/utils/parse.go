package utils

import "encoding/json"

// ParseToStruct takes a dict (map) and parses into a struct
func ParseToStruct[T any](dict map[string]any, out *T) error {
	bytes, err := json.Marshal(dict)
	if err != nil {
		return err
	}
	return json.Unmarshal(bytes, out)
}
