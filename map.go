package fun

import "github.com/rprtr258/fun/exp/zun"

func Keys[K comparable, V any](dict map[K]V) Slice[K] {
	res := make([]K, 0, len(dict))
	zun.Keys(&res, dict)
	return res
}

func Values[K comparable, V any](dict map[K]V) Slice[V] {
	res := make([]V, 0, len(dict))
	zun.Values(&res, dict)
	return res
}

// Entries makes slice of key/value pairs from map.
func Entries[K comparable, V any](dict map[K]V) Slice[Pair[K, V]] {
	res := make([]Pair[K, V], 0, len(dict))
	zun.MapToSlice(&res, dict, func(k K, v V) Pair[K, V] {
		return Pair[K, V]{k, v}
	})
	return res
}

// FindKeyBy returns the key of the first element predicate returns truthy for.
func FindKeyBy[K comparable, V any](dict map[K]V, predicate func(K, V) bool) (K, bool) {
	return zun.FindKeyBy(dict, predicate)
}

// Returns true if map has such key.
func Has[K comparable, V any](dict map[K]V, key K) bool {
	_, ok := dict[key]
	return ok
}

// MapToSlice transforms map to slice using transform function. Order is not guaranteed.
func MapToSlice[K comparable, V, R any](dict map[K]V, f func(K, V) R) Slice[R] {
	res := make([]R, 0, len(dict))
	zun.MapToSlice(&res, dict, f)
	return res
}

// MapFilterToSlice transforms map to slice using transform function and returns only those for which true is returned. Order is not guaranteed.
func MapFilterToSlice[K comparable, V, R any](dict map[K]V, f func(K, V) (R, bool)) Slice[R] {
	res := make([]R, 0, len(dict))
	zun.MapFilterToSlice(&res, dict, f)
	return res
}
