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
	fun.SortBy(func(k int) int { return k }, keys...)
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
	fun.SortBy(func(s string) string { return s }, values...)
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
	fun.SortBy(func(kv fun.Pair[int, string]) int { return kv.K }, entries...)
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
