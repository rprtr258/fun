package fun

import (
	"maps"

	"github.com/rprtr258/fun/exp/zun"
)

type Map[K comparable, V any] map[K]V

func (dict Map[K, V]) Keys() Slice[K] {
	res := make([]K, 0, len(dict))
	zun.Keys(&res, dict)
	return res
}

func (dict Map[K, V]) Values() Slice[V] {
	res := make([]V, 0, len(dict))
	zun.Values(&res, dict)
	return res
}

// Entries makes slice of key/value pairs from map.
func (dict Map[K, V]) Entries() Slice[Pair[K, V]] {
	res := make([]Pair[K, V], 0, len(dict))
	zun.MapToSlice(&res, dict, func(k K, v V) Pair[K, V] {
		return Pair[K, V]{k, v}
	})
	return res
}

// FindKeyBy returns the key of the first element predicate returns truthy for.
func (dict Map[K, V]) FindKeyBy(predicate func(K, V) bool) (K, bool) {
	return zun.FindKeyBy(dict, predicate)
}

// Returns true if map has such key.
func (dict Map[K, V]) Has(key K) bool {
	_, ok := dict[key]
	return ok
}

// ToSlice transforms map to slice using transform function. Order is not guaranteed.
func (dict Map[K, V]) ToSlice[R any](f func(K, V) R) Slice[R] {
	res := make([]R, 0, len(dict))
	zun.MapToSlice(&res, dict, f)
	return res
}

// FilterToSlice transforms map to slice using transform function and returns only those for which true is returned. Order is not guaranteed.
func (dict Map[K, V]) FilterToSlice[R any](f func(K, V) (R, bool)) Slice[R] {
	res := make([]R, 0, len(dict))
	zun.MapFilterToSlice(&res, dict, f)
	return res
}

// Plus makes new Counter with elements counts sums.
func (dict Map[K, V]) Plus[A Addable, _ Equal[V, A]](b map[K]A) map[K]A {
	res := make(map[K]A, max(len(dict), len(b)))
	for k, v := range any(dict).(Map[K, A]) {
		res[k] += v
	}
	for k, v := range b {
		res[k] += v
	}
	return res
}

func (dict Map[K, V]) Merge(b Map[K, V]) Map[K, V] {
	res := make(map[K]V, max(len(dict), len(b)))
	maps.Copy(res, dict)
	maps.Copy(res, b)
	return res
}

func (dict Map[K, V]) MergeFunc(b Map[K, V], f func(V, V) V) Map[K, V] {
	res := make(map[K]V, max(len(dict), len(b)))
	maps.Copy(res, dict)
	for k, v := range b {
		v1, ok := dict[k]
		if ok {
			v1 = f(v1, v)
		}
		res[k] = v1
	}
	return res
}
