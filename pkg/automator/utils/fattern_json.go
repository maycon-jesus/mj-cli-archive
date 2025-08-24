package utils

import (
	"encoding/json"
	"fmt"
	"strconv"
)

// FlattenJSONBytes takes a JSON byte slice and returns a flattened map of string keys to string values.
// It first unmarshals the JSON into an interface{}, then recursively traverses the resulting
// data structure, building a map where nested keys are concatenated with a dot (".") separator.
// For example, the JSON {"a": {"b": 1}} becomes map[string]string{"a.b": "1"}.
// If the input is not valid JSON, or if any error occurs during flattening, the function returns an error.
// The returned map contains all leaf values as strings; non-leaf values are omitted.
// The function is safe for concurrent use as it does not modify any shared state.
func FlattenJSONBytes(jsonData []byte) (map[string]string, error) {
	var data interface{}
	if err := json.Unmarshal(jsonData, &data); err != nil {
		return nil, err
	}

	result := make(map[string]string)
	if err := recursiveFlatten(data, "", result); err != nil {
		return nil, err
	}
	return result, nil
}

// recursiveFlatten traverses a nested data structure (maps, slices, and primitive
// values) and flattens it into a single-level map of string keys to string
// values. The keys are constructed by concatenating nested keys with a dot
// separator, and array indices are appended as numeric suffixes.
//
// Parameters:
//   - value: the current value to process. It may be a map[string]interface{},
//     []interface{}, or a primitive type such as float64, string, bool, etc.
//   - prefix: the accumulated key path for the current value. For the top-level
//     call this should be an empty string.
//   - result: a map that will be populated with the flattened key/value pairs.
//     The map is modified in place.
//
// Returns:
//   - error: any error encountered during processing. Currently the function
//     only returns nil, but the signature allows for future extensions that
//     might need to report errors (e.g., unsupported types).
//
// Example:
//
//	// Given the input map:
//	//   {"a": {"b": 1, "c": [2, 3]}, "d": "text"}
//	// The resulting map will contain:
//	//   "a.b" -> "1"
//	//   "a.c.0" -> "2"
//	//   "a.c.1" -> "3"
//	//   "d" -> "text"
//
// The function handles numeric values by converting them to their string
// representation using strconv.FormatFloat. All other primitive types are
// converted using fmt.Sprintf("%v", value). The function is recursive and
// will process arbitrarily nested structures.
func recursiveFlatten(value interface{}, prefix string, result map[string]string) error {
	switch v := value.(type) {
	case map[string]interface{}:
		for k, val := range v {
			newPrefix := k
			if prefix != "" {
				newPrefix = prefix + "." + k
			}
			if err := recursiveFlatten(val, newPrefix, result); err != nil {
				return err
			}
		}
		return nil

	case []interface{}:
		for i, val := range v {
			newPrefix := fmt.Sprintf("%s.%d", prefix, i)
			if err := recursiveFlatten(val, newPrefix, result); err != nil {
				return err
			}
		}
		return nil

	case float64:
		{
			result[prefix] = strconv.FormatFloat(v, 'f', -1, 64)
			return nil
		}

	default:
		result[prefix] = fmt.Sprintf("%v", v)
		return nil
	}
}
