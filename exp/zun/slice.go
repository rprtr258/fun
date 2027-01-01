package zun

import "miren.dev/proof/constrain"

// len(res) >= len(slice)
func Map[R, T any](
	res []R,
	f func(T) R,
	slice ...T,
) {
	constrain.Needs()
	constrain.Requires(func() bool { return len(res) >= len(slice) })
	constrain.Func(f, constrain.Scoped)
	constrain.NoOverflow()
	constrain.NoLock()

	for i, x := range slice {
		res[i] = f(x)
	}
}

// len(res) >= len(slice)
func MapI[R, T any](
	res []R,
	f func(T, int) R,
	slice ...T,
) {
	constrain.Needs()
	constrain.Requires(func() bool { return len(res) >= len(slice) })
	constrain.Func(f, constrain.Scoped)
	constrain.NoOverflow()
	constrain.NoLock()

	for i, x := range slice {
		res[i] = f(x, i)
	}
}

// len(res) == 0 && cap(res) >= len(slice)
func Filter[T any](
	res *[]T,
	f func(T) bool,
	slice ...T,
) {
	constrain.Needs()
	constrain.Requires(func() bool { return res != nil })
	constrain.Func(f, constrain.Scoped)
	constrain.NoOverflow()
	constrain.NoLock()

	for _, x := range slice {
		if f(x) {
			*res = append(*res, x)
		}
	}
}

// len(res) == 0 && cap(res) >= len(slice)
func FilterI[T any](
	res *[]T,
	f func(T, int) bool,
	slice ...T,
) {
	constrain.Needs()
	constrain.Requires(func() bool { return res != nil })
	constrain.Func(f, constrain.Scoped)
	constrain.NoOverflow()
	constrain.NoLock()

	for i, x := range slice {
		if f(x, i) {
			*res = append(*res, x)
		}
	}
}

// len(res) == 0 && cap(res) >= len(slice)
func FilterMap[R, T any](
	res *[]R,
	f func(T) (R, bool),
	slice ...T,
) {
	constrain.Needs()
	constrain.Requires(func() bool { return res != nil })
	constrain.Func(f, constrain.Scoped)
	constrain.NoOverflow()
	constrain.NoLock()

	for _, x := range slice {
		if y, ok := f(x); ok {
			*res = append(*res, y)
		}
	}
}

// len(res) == 0 && cap(res) >= len(slice)
func FilterMapI[R, T any](
	res *[]R,
	f func(T, int) (R, bool),
	slice ...T,
) {
	constrain.Needs()
	constrain.Requires(func() bool { return res != nil })
	constrain.Func(f, constrain.Scoped)
	constrain.NoOverflow()
	constrain.NoLock()

	for i, x := range slice {
		if y, ok := f(x, i); ok {
			*res = append(*res, y)
		}
	}
}

// len(res) >= len(slice)
// returns first error
func MapErr[R, T any](
	res []R,
	f func(T) (R, error),
	slice ...T,
) error {
	constrain.Needs()
	constrain.Requires(func() bool { return len(res) >= len(slice) })
	constrain.Func(f, constrain.Scoped)
	constrain.NoOverflow()
	constrain.NoLock()

	for i, x := range slice {
		y, err := f(x)
		if err != nil {
			return err
		}

		res[i] = y
	}
	return nil
}

// len(res) >= len(slice)
// returns first error
func MapErrI[R, T any](
	res []R,
	f func(T, int) (R, error),
	slice ...T,
) error {
	constrain.Needs()
	constrain.Requires(func() bool { return len(res) >= len(slice) })
	constrain.Func(f, constrain.Scoped)
	constrain.NoOverflow()
	constrain.NoLock()

	for i, x := range slice {
		y, err := f(x, i)
		if err != nil {
			return err
		}

		res[i] = y
	}
	return nil
}

// len(res) == 0 && cap(res) >= len(dict)
func MapToSlice[K comparable, V, R any](
	res *[]R,
	dict map[K]V,
	f func(K, V) R,
) {
	constrain.Needs()
	constrain.Requires(func() bool { return res != nil })
	constrain.Func(f, constrain.Scoped)
	constrain.NoOverflow()
	constrain.NoLock()

	for k, v := range dict {
		*res = append(*res, f(k, v))
	}
}

// len(res) == 0 && cap(res) >= len(dict)
func MapFilterToSlice[K comparable, V, R any](
	res *[]R,
	dict map[K]V,
	f func(K, V) (R, bool),
) {
	constrain.Needs()
	constrain.Requires(func() bool { return res != nil })
	constrain.Func(f, constrain.Scoped)
	constrain.NoOverflow()
	constrain.NoLock()

	for k, v := range dict {
		y, ok := f(k, v)
		if !ok {
			continue
		}
		*res = append(*res, y)
	}
}

// len(res) == 0 && cap(res) >= len(dict)
func Keys[K comparable, V any](
	res *[]K,
	dict map[K]V,
) {
	constrain.Needs()
	constrain.Requires(func() bool { return res != nil })
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	for k := range dict {
		*res = append(*res, k)
	}
}

// len(res) == 0 && cap(res) >= len(dict)
func Values[K comparable, V any](
	res *[]V,
	dict map[K]V,
) {
	constrain.Needs()
	constrain.Requires(func() bool { return res != nil })
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	for _, v := range dict {
		*res = append(*res, v)
	}
}

// FindKeyBy returns the key of the first element predicate returns truthy for.
func FindKeyBy[K comparable, V any](
	dict map[K]V,
	predicate func(K, V) bool,
) (K, bool) {
	constrain.Needs()
	constrain.Func(predicate, constrain.Scoped)
	constrain.NoOverflow()
	constrain.NoLock()

	for k, v := range dict {
		if predicate(k, v) {
			return k, true
		}
	}

	return *new(K), false
}

// Index returns first found element by predicate along with it's index
func Index[T any](
	find func(T) bool,
	slice ...T,
) (T, int, bool) {
	constrain.Needs()
	constrain.Ensures(func(_ T, i int, _ bool) bool { return -1 <= i && i < len(slice) })
	constrain.Func(find, constrain.Scoped)
	constrain.NoOverflow()
	constrain.NoLock()

	for i, x := range slice {
		if find(x) {
			return x, i, true
		}
	}

	return *new(T), -1, false
}

// IndexI returns first found element by predicate along with it's index
func IndexI[T any](
	find func(T, int) bool,
	slice ...T,
) (T, int, bool) {
	constrain.Needs()
	constrain.Ensures(func(_ T, i int, _ bool) bool { return -1 <= i && i < len(slice) })
	constrain.Func(find, constrain.Scoped)
	constrain.NoOverflow()
	constrain.NoLock()

	for i, x := range slice {
		if find(x, i) {
			return x, i, true
		}
	}

	return *new(T), -1, false
}

// cap(res) >= len(slice)
func SliceToMap[K comparable, V, T any](
	res map[K]V,
	f func(T) (K, V),
	slice ...T,
) {
	constrain.Needs()
	constrain.Requires(func() bool { return res != nil })
	constrain.Func(f, constrain.Scoped)
	constrain.NoOverflow()
	constrain.NoLock()

	for _, t := range slice {
		k, v := f(t)
		res[k] = v
	}
}

// cap(res) >= len(slice)
func SliceToMapI[K comparable, V, T any](
	res map[K]V,
	f func(T, int) (K, V),
	slice ...T,
) {
	constrain.Needs()
	constrain.Requires(func() bool { return res != nil })
	constrain.Func(f, constrain.Scoped)
	constrain.NoOverflow()
	constrain.NoLock()

	for i, t := range slice {
		k, v := f(t, i)
		res[k] = v
	}
}

func Reverse[A any](xs []A) {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoAlloc()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	for i, j := 0, len(xs)-1; i < j; i, j = i+1, j-1 {
		xs[i], xs[j] = xs[j], xs[i]
	}
}

func Subslice[T any](start, end int, slice ...T) []T {
	constrain.Needs()
	constrain.Ensures(func(r []T) bool { return len(r) <= len(slice) })
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoAlloc()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	start = max(start, 0)
	end = min(end, len(slice))
	if start > end {
		return nil
	}
	return slice[start:end]
}

func Fold[T, R any](op func(T, R) R, initial R, slice ...T) R {
	constrain.Needs()
	constrain.Func(op, constrain.Scoped)
	constrain.NoOverflow()
	constrain.NoLock()

	res := initial
	for _, elem := range slice {
		res = op(elem, res)
	}
	return res
}
