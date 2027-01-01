package fun

import (
	"cmp"
	"fmt"
	"slices"

	"miren.dev/proof/constrain"

	"github.com/rprtr258/fun/exp/zun"
)

type Slice[T any] []T

// Map applies function to all elements and returns slice with results.
func (slice Slice[T]) Map[R any, F interface {
	func(T) R | func(T, int) R
}](f F) []R {
	constrain.NoOverflow()
	constrain.Needs()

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
func (slice Slice[T]) Filter[F interface {
	func(T) bool | func(T, int) bool
}](f F) []T {
	constrain.NoOverflow()
	constrain.Needs()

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
func (slice Slice[T]) FilterMap[R any, F interface {
	func(T) (R, bool) | func(T, int) (R, bool) |
		func(T) Option[R] | func(T, int) Option[R]
}](f F) []R {
	constrain.NoOverflow()
	constrain.Needs()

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
func (collection Slice[T]) MapDict[C comparable, _ isComparable[T, C], R any](dict map[C]R) []R {
	constrain.Needs()
	constrain.Ensures(func(r []R) bool { return len(r) == len(collection) })
	constrain.NoBlock()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	result := make([]R, len(collection))
	for i, item := range collection {
		result[i] = dict[any(item).(C)]
	}
	return result
}

// MapErr like `Map` but returns first error got from transform.
func (slice Slice[T]) MapErr[R any, F interface {
	func(T) (R, error) | func(T, int) (R, error)
}](f F) ([]R, error) {
	constrain.Needs()
	constrain.NoOverflow()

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

// Uniq returns unique values of slice.
func (slice Slice[T]) Uniq[C comparable, _ isComparable[T, C]]() Slice[C] {
	constrain.Needs()
	constrain.NoBlock()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	res := make([]C, 0, len(slice))
	seen := make(map[C]struct{}, len(slice))
	for _, xx := range slice {
		x := any(xx).(C)
		if _, ok := seen[x]; !ok {
			seen[x] = struct{}{}
			res = append(res, x)
		}
	}
	return res
}

// Index returns first found element by predicate along with it's index
func (slice Slice[T]) Index[F interface {
	func(T) bool | func(T, int) bool
}](find F) (T, int, bool) {
	constrain.Needs()
	constrain.Ensures(func(_ T, i int, _ bool) bool { return -1 <= i && i < len(slice) })
	constrain.NoOverflow()

	switch f := any(find).(type) {
	case func(T) bool:
		return zun.Index(f, slice...)
	case func(T, int) bool:
		return zun.IndexI(f, slice...)
	default:
		panic("unreachable")
	}
}

// ToMap returns a map containing key-value pairs provided by transform function applied to elements of the given slice.
// If any of two pairs would have the same key the last one gets added to the map.
// The order of keys in returned map is not specified and is not guaranteed to be the same from the original array.
func (slice Slice[T]) ToMap[K comparable, V any, F interface {
	func(T) (K, V) | func(T, int) (K, V)
}](f F) map[K]V {
	constrain.Needs()
	constrain.NoOverflow()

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

// Reverse reverses slice in place.
func (slice Slice[T]) Reverse() {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoAlloc()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	zun.Reverse(slice)
}

// Subslice returns slice from start to end without panicking on out of bounds
func (slice Slice[T]) Subslice(start, end int) Slice[T] {
	constrain.Needs()
	constrain.Ensures(func(r Slice[T]) bool { return len(r) <= len(slice) })
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoAlloc()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	return zun.Subslice(start, end, slice...)
}

// Chunk divides slice into chunks of size chunkSize
func (slice Slice[T]) Chunk(chunkSize int) [][]T {
	constrain.Needs()
	constrain.NoLock()

	if chunkSize <= 0 {
		panic(fmt.Errorf("invalid chunkSize: %d", chunkSize))
	}

	res := make([][]T, 0, len(slice)/chunkSize+1)
	for i := 0; i < len(slice); i += chunkSize {
		res = append(res, slice.Subslice(i, i+chunkSize))
	}
	return res
}

// ConcatMap is like Map but concatenates results
func (slice Slice[T]) ConcatMap[R any](f func(T) []R) Slice[R] {
	constrain.Needs()
	constrain.Func(f, constrain.Scoped)
	constrain.NoOverflow()
	constrain.NoLock()

	res := []R{}
	for _, elem := range slice {
		res = append(res, f(elem)...)
	}
	return res
}

// Flatten flattens lists into single list
func (slice Slice[TS]) Flatten[T any, _ isSlice[TS, T]]() Slice[T] {
	constrain.Needs()
	constrain.NoBlock()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	res := make(Slice[T], 0, len(slice))
	switch any(*new(TS)).(type) {
	case []T:
		for _, s := range slice {
			res = append(res, any(s).([]T)...)
		}
	case Slice[T]:
		for _, s := range slice {
			res = append(res, any(s).(Slice[T])...)
		}
	default:
		panic("unreachable")
	}
	return res
}

// All returns true if all elements satisfy the condition
func (slice Slice[T]) All(condition func(T) bool) bool {
	constrain.Needs()
	constrain.NoOverflow()

	_, _, ok := zun.Index(func(elem T) bool {
		return !condition(elem)
	}, slice...)
	return !ok
}

// Any returns true if any element satisfies the condition
func (slice Slice[T]) Any(condition func(T) bool) bool {
	constrain.Needs()
	constrain.NoOverflow()

	_, _, ok := zun.Index(func(elem T) bool {
		return condition(elem)
	}, slice...)
	return ok
}

// SortBy sorts slice in place by given function
func (slice Slice[T]) SortBy[R cmp.Ordered](by func(T) R) {
	constrain.Needs()
	constrain.NoOverflow()

	slices.SortFunc(slice, func(i, j T) int {
		return cmp.Compare(by(i), by(j))
	})
}

// GroupBy groups elements by key
func (slice Slice[T]) GroupBy[K comparable](by func(T) K) map[K][]T {
	constrain.Needs()
	constrain.Func(by, constrain.Scoped)
	constrain.NoOverflow()
	constrain.NoLock()

	res := map[K][]T{}
	for _, elem := range slice {
		k := by(elem)
		res[k] = append(res[k], elem)
	}
	return res
}

// Contains returns true if an element is present in a collection.
func (slice Slice[T]) Contains[C comparable, _ isComparable[T, C]](needle C) bool {
	constrain.Needs()
	constrain.NoBlock()
	constrain.NoAlloc()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	for _, x := range slice {
		if c, ok := any(x).(C); ok && c == needle {
			return true
		}
	}
	return false
}
