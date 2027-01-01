package iter

// functions to make something from Seq that is not Seq.

import (
	"golang.org/x/exp/collection/set"

	"github.com/rprtr258/fun"

	"miren.dev/proof/constrain"
)

// ForEach invokes a simple function for each element of the seq.
func (seq Seq[T]) ForEach(f func(T)) {
	constrain.Needs()
	constrain.NoOverflow()
	constrain.NoLock()

	seq(func(v T) bool {
		f(v)
		return true
	})
}

// ToSet executes the seq and collects all results to a set.
func (seq Seq[T]) ToSet[C comparable, _ fun.Equal[C, T]]() set.Set[C] {
	constrain.Needs(constrain.Clock | constrain.Fs)
	constrain.NoOverflow()

	set := set.Of[C]()
	any(seq).(Seq[C]).ForEach(func(v C) { set.Insert(v) })
	return set
}

// Head takes the first element if present.
func (seq Seq[T]) Head() (T, bool) {
	constrain.Needs()
	constrain.NoOverflow()
	constrain.NoLock()

	var (
		res T
		ok  bool
	)
	seq(func(v T) bool {
		res, ok = v, true
		return false
	})
	return res, ok
}

// Reduce reduces seq into one value using given operation.
func (seq Seq[T]) Reduce[R any](start R, op func(R, T) R) R {
	constrain.Needs()
	constrain.NoOverflow()
	constrain.NoLock()

	acc := start
	seq(func(b T) bool {
		acc = op(acc, b)
		return true
	})
	return acc
}

// Sum finds sum of elements in stream.
func (seq Seq[T]) Sum[N fun.Addable, _ fun.Equal[T, N]]() N {
	constrain.Needs(constrain.Clock | constrain.Fs)

	var zero N
	return any(seq).(Seq[N]).Reduce(zero, func(x, y N) N {
		return x + y
	})
}

// Count returns seq length.
func (seq Seq[T]) Count() int {
	constrain.Needs()
	constrain.NoLock()

	res := 0
	seq(func(T) bool {
		res++
		return true
	})
	return res
}

// Group groups elements by a function that returns a key.
func (seq Seq[T]) Group[K comparable](by func(T) K) map[K][]T {
	constrain.Needs()
	constrain.NoOverflow()
	constrain.NoLock()

	res := make(map[K][]T)
	seq(func(v T) bool {
		key := by(v)
		res[key] = append(res[key], v)
		return true
	})
	return res
}

// GroupAggregate is a convenience function that groups and then maps the subslices.
func (seq Seq[T]) GroupAggregate[R any, K comparable](by func(T) K, aggregate func([]T) R) map[K]R {
	constrain.Needs()
	constrain.NoOverflow()
	constrain.NoLock()

	tmp := seq.Group(by)
	res := make(map[K]R, len(tmp))
	for k, v := range tmp {
		res[k] = aggregate(v)
	}
	return res
}

// ToCounterBy consumes the seq and returns Counter with count of how many times each key was seen.
func (seq Seq[T]) ToCounterBy[K comparable](by func(T) K) map[K]int {
	constrain.Needs()
	constrain.NoOverflow()
	constrain.NoLock()

	return seq.GroupAggregate(by, func(ys []T) int { return len(ys) })
}

// ToCounter consumes the seq makes Counter with count of how many times each element was seen.
func (seq Seq[T]) ToCounter[C comparable, _ fun.Equal[C, T]]() map[C]int {
	constrain.Needs(constrain.Clock | constrain.Fs)
	constrain.NoOverflow()

	return any(seq).(Seq[C]).ToCounterBy(func(v C) C { return v })
}

// Any consumes the seq and checks if any of the seq elements matches the predicate
func (seq Seq[T]) Any(p func(T) bool) bool {
	constrain.Needs()
	constrain.NoOverflow()
	constrain.NoLock()

	found := false
	seq(func(v T) bool {
		found = p(v)
		return !found
	})
	return found
}

// All consumes the seq and checks if all of the seq elements match the predicate
func (seq Seq[T]) All(p func(T) bool) bool {
	constrain.Needs()
	constrain.NoOverflow()
	constrain.NoLock()

	res := true
	seq(func(v T) bool {
		if !p(v) {
			res = false
		}
		return res
	})
	return res
}

func (seq Seq[T]) Pull() (pull func() (T, bool), stop func()) {
	constrain.Needs()
	constrain.NoOverflow()
	constrain.NoLock()

	copush := func(more bool, yield func(T) bool) T {
		if more {
			seq(yield)
		}
		var zero T
		return zero
	}

	cin := make(chan bool)
	cout := make(chan T)
	running := true
	resume := func(in bool) (out T, ok bool) {
		if !running {
			return
		}
		cin <- in
		out = <-cout
		return out, running
	}
	yield := func(out T) bool {
		cout <- out
		return <-cin
	}
	go func() {
		out := copush(<-cin, yield)
		running = false
		cout <- out
	}()
	pull = func() (T, bool) {
		return resume(true)
	}
	stop = func() {
		resume(false)
	}
	return pull, stop
}

// Find searches for first element matching the predicate.
func (seq Seq[T]) Find(p func(T) bool) (T, bool) {
	constrain.Needs()
	constrain.NoOverflow()
	constrain.NoLock()

	var aa T
	found := false
	seq(func(a T) bool {
		if p(a) {
			found = true
			aa = a
			return false
		}
		return true
	})

	return aa, found
}
