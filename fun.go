package fun

import (
	"fmt"
	"log"

	"miren.dev/proof/constrain"
)

// Pair is a data structure that has two values.
type Pair[K, V any] struct {
	K K
	V V
}

// Returns zero value of given type.
func Zero[T any]() T {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoAlloc()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	var zero T
	return zero
}

// ToString converts the value to string.
func ToString[A any](a A) string {
	constrain.Needs()
	constrain.NoOverflow()
	constrain.NoLock()

	return fmt.Sprintf("%v", a)
}

// DebugP returns function that prints prefix with element and returns it.
// Useful for debug printing.
func DebugP[V any](prefix string) func(V) V {
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()
	constrain.Needs(constrain.Clock | constrain.Fs)

	return func(v V) V {
		// TODO: print place
		log.Println(prefix, v)
		return v
	}
}

// Debug returns function that prints element and returns it.
// Useful for debug printing.
func Debug[V any](v V) V {
	constrain.NoOverflow()
	constrain.NoLock()
	constrain.Needs(constrain.Clock | constrain.Fs)

	// TODO: print place
	log.Println(v)
	return v
}

// Returns first value for which true is returned.
func Cond[R any](defaultValue R, cases ...func() (R, bool)) R {
	constrain.Needs()
	constrain.NoOverflow()

	for _, case_ := range cases {
		if res, ok := case_(); ok {
			return res
		}
	}

	return defaultValue
}

// Returns value from pointer. If pointer is nil returns zero value.
func Deref[T any](ptr *T) T {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoAlloc()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	if ptr == nil {
		return Zero[T]()
	}
	return *ptr
}

// Returns value after applying endomorphisms. Endomorphism is just function from type to itself.
func Pipe[T any](t T, endos ...func(T) T) T {
	constrain.Needs()
	constrain.NoOverflow()

	for _, endo := range endos {
		t = endo(t)
	}
	return t
}
