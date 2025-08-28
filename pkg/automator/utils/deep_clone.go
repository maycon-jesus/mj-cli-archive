package utils

import "encoding/json"

func DeepClone[T any](src T, dst *T) error {
	bytes, err := json.Marshal(src)
	if err != nil {
		return err
	}
	return json.Unmarshal(bytes, dst)
}

func DeepClonePtr[T any](src *T, dst **T) error {
	bytes, err := json.Marshal(src)
	if err != nil {
		return err
	}
	*dst = new(T)
	return json.Unmarshal(bytes, *dst)
}

func DeepCloneSlice[T any](src []T, dst *[]T) error {
	bytes, err := json.Marshal(src)
	if err != nil {
		return err
	}
	return json.Unmarshal(bytes, dst)
}
