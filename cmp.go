// Utilities utilizing values comparison.
package fun

import (
	"cmp"

	"miren.dev/proof/constrain"
)

// Clamp returns x clamped between low and high
func Clamp[T cmp.Ordered](x, low, high T) T {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoAlloc()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	return max(low, min(x, high))
}

// MinBy returns the minimum of the given values using the given order function
func MinBy[T any, R cmp.Ordered](order func(T) R, xs ...T) T {
	constrain.Needs()
	constrain.Func(order, constrain.Scoped)
	constrain.NoOverflow()
	constrain.NoLock()

	if len(xs) == 0 {
		return Zero[T]()
	}

	res := xs[0]
	fres := order(res)
	for _, x := range xs[1:] {
		if fx := order(x); fres > fx {
			res, fres = x, fx
		}
	}
	return res
}

// MaxBy returns the maximum of the given values using the given order function
func MaxBy[T any, R cmp.Ordered](order func(T) R, xs ...T) T {
	constrain.Needs()
	constrain.Func(order, constrain.Scoped)
	constrain.NoOverflow()
	constrain.NoLock()

	if len(xs) == 0 {
		return Zero[T]()
	}

	res := xs[0]
	fres := order(res)
	for _, x := range xs[1:] {
		if fx := order(x); fres < fx {
			res, fres = x, fx
		}
	}
	return res
}
