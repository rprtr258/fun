package fun_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/rprtr258/assert"
	"github.com/rprtr258/fun"
)

func TestToString(t *testing.T) {
	t.Parallel()

	assert.Equal(t, "1", fun.ToString(1))
}

func ExampleZero() {
	fmt.Println(fun.Zero[int]())
	// Output: 0
}

func ExampleDebug() {
	fmt.Println(fun.Debug(2+2) * 2)
	// Output: 8
}

func ExampleCond() {
	fmt.Println(fun.Cond(
		1,
		func() (int, bool) { return 2, true },
		func() (int, bool) { return 3, false },
	))
	// 2
}

func ExampleDeref() {
	fmt.Println(fun.Deref[int](nil))
	fmt.Println(fun.Deref(new(int)))
	x := 1
	fmt.Println(fun.Deref(&x))
	// Output:
	// 0
	// 0
	// 1
}

func ExamplePipe() {
	fmt.Println(fun.Pipe(
		"hello  ",
		strings.TrimSpace,
		strings.NewReplacer("l", "|").Replace,
		strings.ToUpper,
	))
	// Output: HE||O
}

func ExampleIF() {
	fmt.Println(fun.IF(true, 1, 0))
	// Output: 1
}

func ExampleIf() {
	fun.If(true, 1).Else(0)
	fun.If(false, 1).ElseF(func() int { return 0 })
	fun.If(false, 1).ElseIf(true, 2).Else(3)
	// fun.If(true, db.Get(0)).Else(db.Get(1))
	// Output:
	// 1
	// 0
	// 2
	// db.Get(0) result, db.Get called two times
}

func ExampleIfF() {
	fun.IfF(false, func() int { return 1 }).Else(0)

	// fun.IfF(true, func() Thing { return db.Get(0) }).ElseF(func() Thing { return db.Get(1) })
	// Output:
	// 0
	// db.Get(0) result, db.Get called once
}

func ExampleSwitch() {
	fmt.Println(fun.Switch("one", -1).
		Case(0, "zero").
		Case(1, "one").
		Case(2, "two").
		End())
	// Output: 1
}
