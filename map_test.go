package fun_test

import (
	"fmt"
	"testing"

	"github.com/rprtr258/assert"
	"github.com/rprtr258/fun"
)

func ExampleMap_Keys() {
	dict := fun.Map[int, string]{
		0: "zero",
		1: "one",
		2: "two",
	}
	keys := dict.Keys()
	keys.SortBy(func(k int) int { return k })
	fmt.Println(keys)
	// Output: [0 1 2]
}

func ExampleMap_Values() {
	dict := fun.Map[int, string]{
		0: "zero",
		1: "one",
		2: "two",
	}
	values := dict.Values()
	values.SortBy(func(s string) string { return s })
	fmt.Println(values)
	// Output: [one two zero]
}

func ExampleMap_Entries() {
	dict := fun.Map[int, string]{
		0: "zero",
		1: "one",
		2: "two",
	}
	entries := dict.Entries()
	entries.SortBy(func(kv fun.Pair[int, string]) int { return kv.K })
	fmt.Println(entries)
	// Output: [{0 zero} {1 one} {2 two}]
}

func ExampleMap_FindKeyBy() {
	dict := fun.Map[int, string]{
		0: "zero",
		1: "one",
		2: "two",
	}
	fmt.Println(dict.FindKeyBy(func(k int, v string) bool {
		return v == "zero"
	}))
	// Output: 0 true
}

func ExampleMap_Has() {
	dict := fun.Map[int, string]{
		0: "zero",
		1: "one",
		2: "two",
	}
	fmt.Println(dict.Has(2))
	// Output: true
}

func ExampleMap_ToSlice() {
	dict := fun.Map[int, string]{
		0: "zero",
		1: "one",
		2: "two",
	}
	slice := dict.ToSlice(func(k int, v string) string {
		return fmt.Sprintf("%d=%s", k, v)
	})
	slice.SortBy(func(s string) string { return s })
	fmt.Println(slice)
	// Output: [0=zero 1=one 2=two]
}

func ExampleMap_FilterToSlice() {
	dict := fun.Map[int, string]{
		0: "zero",
		1: "one",
		2: "two",
	}
	slice := dict.FilterToSlice(func(k int, v string) (string, bool) {
		return fmt.Sprintf("%d=%s", k, v), k%2 == 0
	})
	slice.SortBy(func(s string) string { return s })
	fmt.Println(slice)
	// Output: [0=zero 2=two]
}

func TestMap_Plus_Empty(t *testing.T) {
	t.Parallel()

	c1 := fun.Map[int, int]{}
	c2 := fun.Map[int, int]{2: 1}
	got := c1.Plus[int, *int](c2)
	assert.Equal(t, map[int]int{2: 1}, got)
}

func TestMap_Plus_String(t *testing.T) {
	t.Parallel()

	c1 := fun.Map[int, string]{2: "b", 3: "c"}
	c2 := fun.Map[int, string]{2: "a"}
	got := c1.Plus[string, *string](c2)
	assert.Equal(t, map[int]string{2: "ba", 3: "c"}, got)
}

func ExampleMap_Plus() {
	c1 := fun.Map[int, int]{1: 1, 2: 2}
	c2 := fun.Map[int, int]{2: 1}
	fmt.Println(c1.Plus[int, *int](c2))
	// Output: map[1:1 2:3]
}

func ExampleMap_Merge() {
	c1 := fun.Map[int, int]{1: 1, 2: 2}
	c2 := fun.Map[int, int]{2: 1}
	got := c1.Merge(c2)
	fmt.Println(got)
	// Output: map[1:1 2:1]
}

func ExampleMap_MergeFunc() {
	c1 := fun.Map[int, int]{1: 1, 2: 2}
	c2 := fun.Map[int, int]{2: 1}
	got := c1.MergeFunc(c2, func(x, y int) int { return max(x, y) })
	fmt.Println(got)
	// Output: map[1:1 2:2]
}
