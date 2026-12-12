package fun

import (
	"cmp"
	"fmt"
	"slices"

	"github.com/rprtr258/fun/exp/zun"
)

// Map applies function to all elements and returns slice with results.
func Map[R, T any, F interface {
	func(T) R | func(T, int) R
}](f F, slice ...T) []R {
	if slice == nil {
		return nil
	}

	res := make([]R, len(slice))
	switch f := any(f).(type) {
	case func(T) R:
		zun.Map(res, f, slice...)
	case func(T, int) R:
		zun.MapI(res, f, slice...)
	default:
		panic("unreachable")
	}
	return res
}

// Filter slice elements using given predicate.
func Filter[T any, F interface {
	func(T) bool | func(T, int) bool
}](f F, slice ...T) []T {
	res := make([]T, 0, len(slice))
	switch f := any(f).(type) {
	case func(T) bool:
		zun.Filter(&res, f, slice...)
	case func(T, int) bool:
		zun.FilterI(&res, f, slice...)
	default:
		panic("unreachable")
	}
	return res
}

// FilterMap transform each element, leaving only those for which true is returned.
func FilterMap[R, T any, F interface {
	func(T) (R, bool) | func(T, int) (R, bool) |
		func(T) Option[R] | func(T, int) Option[R]
}](f F, slice ...T) []R {
	res := make([]R, 0, len(slice))
	switch f := any(f).(type) {
	case func(T) (R, bool):
		zun.FilterMap(&res, f, slice...)
	case func(T, int) (R, bool):
		zun.FilterMapI(&res, f, slice...)
	case func(T) Option[R]:
		zun.FilterMap(&res, func(x T) (R, bool) {
			return f(x).Unpack()
		}, slice...)
	case func(T, int) Option[R]:
		zun.FilterMapI(&res, func(x T, i int) (R, bool) {
			return f(x, i).Unpack()
		}, slice...)
	default:
		panic("unreachable")
	}
	return res
}

// MapDict like `Map` but uses dictionary instead of transform function.
func MapDict[T comparable, R any](dict map[T]R, collection ...T) []R {
	result := make([]R, len(collection))
	for i, item := range collection {
		result[i] = dict[item]
	}
	return result
}

// MapErr like `Map` but returns first error got from transform.
func MapErr[R, T any, F interface {
	func(T) (R, error) | func(T, int) (R, error)
}](f F, slice ...T) ([]R, error) {
	res := make([]R, len(slice))
	switch f := any(f).(type) {
	case func(T) (R, error):
		if err := zun.MapErr(res, f, slice...); err != nil {
			return nil, err
		}
	case func(T, int) (R, error):
		if err := zun.MapErrI(res, f, slice...); err != nil {
			return nil, err
		}
	default:
		panic("unreachable")
	}
	return res, nil
}

// MapToSlice transforms map to slice using transform function. Order is not guaranteed.
func MapToSlice[K comparable, V, R any](dict map[K]V, f func(K, V) R) []R {
	res := make([]R, 0, len(dict))
	zun.MapToSlice(&res, dict, f)
	return res
}

// MapFilterToSlice transforms map to slice using transform function and returns only those for which true is returned. Order is not guaranteed.
func MapFilterToSlice[K comparable, V, R any](dict map[K]V, f func(K, V) (R, bool)) []R {
	res := make([]R, 0, len(dict))
	zun.MapFilterToSlice(&res, dict, f)
	return res
}

// Uniq returns unique values of slice.
func Uniq[T comparable](collection ...T) []T {
	res := make([]T, 0, len(collection))
	seen := make(map[T]struct{}, len(collection))
	for _, x := range collection {
		if _, ok := seen[x]; !ok {
			seen[x] = struct{}{}
			res = append(res, x)
		}
	}
	return res
}

// Index returns first found element by predicate along with it's index
func Index[T any, F interface {
	func(T) bool | func(T, int) bool
}](find F, slice ...T) (T, int, bool) {
	switch f := any(find).(type) {
	case func(T) bool:
		return zun.Index(f, slice...)
	case func(T, int) bool:
		return zun.IndexI(f, slice...)
	default:
		panic("unreachable")
	}
}

// Contains returns true if an element is present in a collection.
func Contains[T comparable](needle T, slice ...T) bool {
	return zun.Contains(needle, slice...)
}

// SliceToMap returns a map containing key-value pairs provided by transform function applied to elements of the given slice.
// If any of two pairs would have the same key the last one gets added to the map.
// The order of keys in returned map is not specified and is not guaranteed to be the same from the original array.
func SliceToMap[K comparable, V, T any, F interface {
	func(T) (K, V) | func(T, int) (K, V)
}](f F, slice ...T) map[K]V {
	res := make(map[K]V, len(slice))
	switch f := any(f).(type) {
	case func(T) (K, V):
		zun.SliceToMap(res, f, slice...)
	case func(T, int) (K, V):
		zun.SliceToMapI(res, f, slice...)
	default:
		panic("unreachable")
	}
	return res
}

// Copy slice
func Copy[T any](slice ...T) []T {
	res := make([]T, len(slice))
	copy(res, slice)
	return res
}

// ReverseInplace reverses slice in place.
func ReverseInplace[A any](xs []A) {
	zun.Reverse(xs)
}

// Subslice returns slice from start to end without panicking on out of bounds
func Subslice[T any](start, end int, slice ...T) []T {
	return zun.Subslice(start, end, slice...)
}

// Chunk divides slice into chunks of size chunkSize
func Chunk[T any](chunkSize int, slice ...T) [][]T {
	if chunkSize <= 0 {
		panic(fmt.Errorf("invalid chunkSize: %d", chunkSize))
	}

	res := make([][]T, 0, len(slice)/chunkSize+1)
	for i := 0; i < len(slice); i += chunkSize {
		res = append(res, Subslice(i, i+chunkSize, slice...))
	}
	return res
}

// ConcatMap is like Map but concatenates results
func ConcatMap[T, R any](f func(T) []R, slice ...T) []R {
	res := []R{}
	for _, elem := range slice {
		res = append(res, f(elem)...)
	}
	return res
}

// Flatten flattens lists into single list
func Flatten[T any](slice ...[]T) []T {
	newLen := zun.Fold(func(x []T, acc int) int { return acc + len(x) }, 0, slice...)
	res := make([]T, 0, newLen)
	for _, elem := range slice {
		res = append(res, elem...)
	}
	return res
}

// All returns true if all elements satisfy the condition
func All[T any](condition func(T) bool, slice ...T) bool {
	_, _, ok := zun.Index(func(elem T) bool {
		return !condition(elem)
	}, slice...)
	return !ok
}

// Any returns true if any element satisfies the condition
func Any[T any](condition func(T) bool, slice ...T) bool {
	_, _, ok := zun.Index(func(elem T) bool {
		return condition(elem)
	}, slice...)
	return ok
}

// SortBy sorts slice in place by given function
func SortBy[T any, R cmp.Ordered](by func(T) R, slice ...T) {
	slices.SortFunc(slice, func(i, j T) int {
		return cmp.Compare(by(i), by(j))
	})
}

// GroupBy groups elements by key
func GroupBy[T any, K comparable](by func(T) K, slice ...T) map[K][]T {
	res := map[K][]T{}
	for _, elem := range slice {
		k := by(elem)
		res[k] = append(res[k], elem)
	}
	return res
}
