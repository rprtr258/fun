// Package stream provides a way to construct data processing streams from smaller pieces.
package iter

import (
	"cmp"
	"fmt"
	"iter"
	"slices"

	"miren.dev/proof/constrain"

	"github.com/rprtr258/fun"
	"golang.org/x/exp/collection/set"
)

type (
	Seq[T any]     iter.Seq[T]
	Seq2[K, V any] iter.Seq2[K, V]
)

func (seq Seq[T]) Slice() []T {
	constrain.Needs()
	constrain.NoOverflow()
	constrain.NoLock()

	return slices.Collect(iter.Seq[T](seq))
}

func (seq Seq[T]) Chain(other Seq[T]) Seq[T] {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	return Concat(seq, other)
}

// Map converts values of the stream.
func (seq Seq[T]) Map[R any](f func(T) R) Seq[R] {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	return func(yield func(R) bool) {
		seq(func(a T) bool {
			return yield(f(a))
		})
	}
}

func (seq Seq[T]) MapTo2[K, V any](f func(T) (K, V)) Seq2[K, V] {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	return func(yield func(K, V) bool) {
		seq(func(a T) bool {
			return yield(f(a))
		})
	}
}

func (seq Seq2[K, V]) MapFrom2[T any](f func(K, V) T) Seq[T] {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	return func(yield func(T) bool) {
		for k, v := range seq {
			if !yield(f(k, v)) {
				break
			}
		}
	}
}

func (seq Seq2[A, B]) Map2[K, V any](f func(A, B) (K, V)) Seq2[K, V] {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	return func(yield func(K, V) bool) {
		seq(func(a A, b B) bool {
			return yield(f(a, b))
		})
	}
}

// Concat returns an iterator over the concatenation of the sequences.
func Concat[T any](seqs ...Seq[T]) Seq[T] {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	return func(yield func(T) bool) {
		for _, seq := range seqs {
			cont := true
			seq(func(v T) bool {
				cont = cont && yield(v)
				return cont
			})
			if !cont {
				return
			}
		}
	}
}

// MergeFunc merges two sequences of values ordered by the function f.
// Values appear in the output once for each time they appear in x
// and once for each time they appear in y.
// When equal values appear in both sequences,
// the output contains the values from x before the values from y.
// If the two input sequences are not ordered by f,
// the output sequence will not be ordered by f,
// but it will still contain every value from x and y exactly once.
func (seq Seq[T]) MergeFunc(y Seq[T], f func(T, T) int) Seq[T] {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.NoOverflow()
	constrain.NoLock()

	return func(yield func(T) bool) {
		next, stop := y.Pull()
		defer stop()
		vy, ok := next()
		seq(func(vx T) bool {
			for ok && f(vx, vy) > 0 {
				if !yield(vy) {
					return false
				}
				vy, ok = next()
			}
			return yield(vx)
		})

		for ; ok; vy, ok = next() {
			if !yield(vy) {
				return
			}
		}
	}
}

// Merge merges two sequences of ordered values.
// Values appear in the output once for each time they appear in x
// and once for each time they appear in y.
// If the two input sequences are not ordered,
// the output sequence will not be ordered,
// but it will still contain every value from x and y exactly once.
//
// Merge is equivalent to calling MergeFunc with cmp.Compare[V]
// as the ordering function.
func (seq Seq[T]) Merge[R cmp.Ordered, _ fun.Equal[T, R]](y Seq[R]) Seq[R] {
	constrain.Needs(constrain.Clock | constrain.Fs)
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.NoOverflow()
	constrain.NoLock()

	return any(seq).(Seq[R]).MergeFunc(y, cmp.Compare[R])
}

// FlatMap maps stream using function and concatenates result streams into one.
func (seq Seq[T]) FlatMap[R any](f func(T) Seq[R]) Seq[R] {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	return func(yield func(R) bool) {
		seq(func(in T) bool {
			cont := true
			f(in)(func(out R) bool {
				cont = cont && yield(out)
				return cont
			})
			return cont
		})
	}
}

// Flatten simplifies a stream of streams to just the stream of values by concatenating all inner streams.
func (seq Seq[T]) Flatten[V any, _ fun.Equal[T, Seq[V]]]() Seq[V] {
	constrain.Needs(constrain.Clock | constrain.Fs)
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	return func(yield func(V) bool) {
		any(seq).(Seq[Seq[V]])(func(seq Seq[V]) bool {
			cont := true
			seq(func(v V) bool {
				cont = cont && yield(v)
				return cont
			})
			return cont
		})
	}
}

// Chunked groups elements by n and produces a stream of slices.
// Produced chunks must not be retained.
func (seq Seq[T]) Chunked[TS []T](n int) Seq[TS] {
	constrain.Needs()
	constrain.NoOverflow()
	constrain.NoLock()

	if n <= 0 {
		panic(fmt.Sprintf("Chunk must be of positive size, but %d given", n))
	}

	return func(yield func(TS) bool) {
		chunk := make([]T, 0, n)
		seq(func(v T) bool {
			chunk = append(chunk, v)
			if len(chunk) == n {
				if !yield(chunk) {
					return false
				}

				chunk = chunk[:0]
			}
			return true
		})

		if len(chunk) != 0 {
			yield(chunk)
		}
	}
}

// Intersperse adds a separator after each stream element.
func (seq Seq[T]) Intersperse(sep T) Seq[T] {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	return func(yield func(T) bool) {
		isFirst := true
		seq(func(v T) bool {
			if !isFirst && !yield(sep) {
				return false
			}

			isFirst = false

			return yield(v)
		})
	}
}

func (seq Seq2[K, V]) Keys() Seq[K] {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	return seq.MapFrom2(func(k K, _ V) K {
		return k
	})
}

func (seq Seq2[K, V]) Values() Seq[V] {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	return seq.MapFrom2(func(_ K, v V) V {
		return v
	})
}

// Repeat appends the same stream infinitely.
func (seq Seq[T]) Repeat() Seq[T] {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.NoOverflow()
	constrain.NoLock()

	return func(yield func(T) bool) {
		for {
			cont := true
			seq(func(x T) bool {
				cont = cont && yield(x)
				return cont
			})
			if !cont {
				return
			}
		}
	}
}

// Take cuts the stream after n elements.
func (seq Seq[T]) Take(n int) Seq[T] {
	constrain.Needs()
	constrain.NoLock()

	if n < 0 {
		panic(fmt.Sprintf("Take size must be non-negative, but %d given", n))
	}

	return func(yield func(T) bool) {
		took := 0
		seq(func(v T) bool {
			if took == n {
				return false
			}

			took++
			return yield(v)
		})
	}
}

// Skip skips n elements in the stream.
func (seq Seq[T]) Skip(n int) Seq[T] {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoLock()

	return func(yield func(T) bool) {
		skipped := 0
		seq(func(v T) bool {
			if skipped == n {
				if !yield(v) {
					return false
				}
			} else {
				skipped++
			}
			return true
		})
	}
}

// Filter leaves in the stream only the elements that satisfy the given predicate.
func (seq Seq[T]) Filter(p func(T) bool) Seq[T] {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	return func(yield func(T) bool) {
		seq(func(v T) bool {
			return !p(v) || yield(v)
		})
	}
}

// TakeWhile takes elements while predicate is true.
func (seq Seq[T]) TakeWhile(p func(T) bool) Seq[T] {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	return func(yield func(T) bool) {
		seq(func(v T) bool {
			return p(v) && yield(v)
		})
	}
}

// DebugSeq prints every processed element, without changing it.
func (seq Seq[T]) DebugSeq() Seq[T] {
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()
	constrain.Needs(constrain.Clock | constrain.Fs)

	return seq.Map(fun.Debug[T])
}

// DebugSeqP prints every processed element, without changing it.
func (seq Seq[T]) DebugSeqP(prefix string) Seq[T] {
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.Needs(constrain.Clock | constrain.Fs)

	return seq.Map(fun.DebugP[T](prefix))
}

// Unique makes stream of unique elements.
func (seq Seq[T]) Unique[V comparable, _ fun.Equal[T, V]]() Seq[V] {
	constrain.Needs(constrain.Clock | constrain.Fs)
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.NoOverflow()
	constrain.NoLock()

	seen := set.Of[V]()
	return func(yield func(V) bool) {
		any(seq).(Seq[V])(func(x V) bool {
			if !seen.Contains(x) {
				if !yield(x) {
					return false
				}
				seen.Insert(x)
			}
			return true
		})
	}
}

// MapFilter applies function to every element and leaves only elements that are not None.
func (seq Seq[T]) MapFilter[R any](f func(T) (R, bool)) Seq[R] {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	return func(yield func(R) bool) {
		seq(func(a T) bool {
			b, ok := f(a)
			return !ok || yield(b)
		})
	}
}

// Paged makes stream from stream of pages of elements represented as slices.
func (seq Seq[TS]) Paged[T any, _ fun.Equal[TS, []T]]() Seq[T] {
	constrain.Needs(constrain.Clock | constrain.Fs)
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	return any(seq).(Seq[[]T]).FlatMap(func(vs []T) Seq[T] {
		return FromMany(vs...)
	})
}
