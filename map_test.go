package fun_test

import (
	"fmt"

	"github.com/rprtr258/fun"
)

func ExampleKeys() {
	dict := map[int]string{
		0: "zero",
		1: "one",
		2: "two",
	}
	keys := fun.Keys(dict)
	keys.SortBy(func(k int) int { return k })
	fmt.Println(keys)
	// Output: [0 1 2]
}

func ExampleValues() {
	dict := map[int]string{
		0: "zero",
		1: "one",
		2: "two",
	}
	values := fun.Values(dict)
	values.SortBy(func(s string) string { return s })
	fmt.Println(values)
	// Output: [one two zero]
}

func ExampleEntries() {
	dict := map[int]string{
		0: "zero",
		1: "one",
		2: "two",
	}
	entries := fun.Entries(dict)
	entries.SortBy(func(kv fun.Pair[int, string]) int { return kv.K })
	fmt.Println(entries)
	// Output: [{0 zero} {1 one} {2 two}]
}

func ExampleFindKeyBy() {
	dict := map[int]string{
		0: "zero",
		1: "one",
		2: "two",
	}
	fmt.Println(fun.FindKeyBy(dict, func(k int, v string) bool {
		return v == "zero"
	}))
	// Output: 0 true
}

func ExampleHas() {
	dict := map[int]string{
		0: "zero",
		1: "one",
		2: "two",
	}
	fmt.Println(fun.Has(dict, 2))
	// Output: true
}

func ExampleMapToSlice() {
	dict := map[int]string{
		0: "zero",
		1: "one",
		2: "two",
	}
	slice := fun.MapToSlice(dict, func(k int, v string) string {
		return fmt.Sprintf("%d=%s", k, v)
	})
	slice.SortBy(func(s string) string { return s })
	fmt.Println(slice)
	// Output: [0=zero 1=one 2=two]
}

func ExampleMapFilterToSlice() {
	dict := map[int]string{
		0: "zero",
		1: "one",
		2: "two",
	}
	slice := fun.MapFilterToSlice(dict, func(k int, v string) (string, bool) {
		return fmt.Sprintf("%d=%s", k, v), k%2 == 0
	})
	slice.SortBy(func(s string) string { return s })
	fmt.Println(slice)
	// Output: [0=zero 2=two]
}
