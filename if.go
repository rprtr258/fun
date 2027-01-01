package fun

import "miren.dev/proof/constrain"

// Simple ternary function.
func IF[T any](predicate bool, ifTrue, ifFalse T) T {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoAlloc()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	if predicate {
		return ifTrue
	}
	return ifFalse
}

type ifElse[T any] struct {
	value     func() T
	predicate bool
}

// Returns value from branch for which predicate is true. `F` suffix can be used to get values not evaluated immediately.
func If[T any](predicate bool, value T) ifElse[T] { //nolint:revive // don't export type
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	return ifElse[T]{
		predicate: predicate,
		value:     func() T { return value },
	}
}

func IfF[T any](predicate bool, value func() T) ifElse[T] { //nolint:revive // don't export type
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	return ifElse[T]{
		predicate: predicate,
		value:     value,
	}
}

func (i ifElse[T]) ElseIf(predicate bool, value T) ifElse[T] {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	if i.predicate {
		return i
	}

	return ifElse[T]{
		predicate: predicate,
		value:     func() T { return value },
	}
}

func (i ifElse[T]) ElseIfF(predicate bool, value func() T) ifElse[T] {
	constrain.Needs()
	constrain.NoPanic()
	constrain.NoBlock()
	constrain.NoWrite()
	constrain.Terminates()
	constrain.NoOverflow()
	constrain.NoLock()

	if i.predicate {
		return i
	}

	return ifElse[T]{
		predicate: predicate,
		value:     value,
	}
}

func (i ifElse[T]) Else(value T) T {
	constrain.Needs()
	constrain.NoOverflow()

	if i.predicate {
		return i.value()
	}
	return value
}

func (i ifElse[T]) ElseF(value func() T) T {
	constrain.Needs()
	constrain.Func(value, constrain.Scoped)
	constrain.NoOverflow()

	if i.predicate {
		return i.value()
	}
	return value()
}

func (i ifElse[T]) ElseDeref(value *T) T {
	constrain.Needs()
	constrain.NoOverflow()

	if i.predicate {
		return i.value()
	}
	return *value
}
