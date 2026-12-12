package fun_test

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"testing"

	"github.com/rprtr258/assert"
	"github.com/rprtr258/fun"
)

func ExampleMap() {
	fmt.Println(fun.Map[string, int64](func(x int64, _ int) string {
		return strconv.FormatInt(x, 10)
	}, 0, 1, 2))
	// Output: [0 1 2]
}

func TestMap_noIndex(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		slice    []int
		f        func(int) int
		expected []int
	}{
		"example": {
			slice: []int{1, 2, 3},
			f: func(x int) int {
				return x + 1
			},
			expected: []int{2, 3, 4},
		},
		"empty slice": {
			slice: []int{},
			f: func(x int) int {
				return x + 1
			},
			expected: []int{},
		},
		"nil": {
			slice: nil,
			f: func(x int) int {
				return x + 1
			},
			expected: nil,
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			assert.Equal(t, test.expected, fun.Map[int](test.f, test.slice...))
		})
	}
}

func ExampleFilter() {
	fmt.Println(fun.Filter[int64](func(x int64, _ int) bool {
		return x%2 == 0
	}, 0, 1, 2))
	// Output: [0 2]
}

func ExampleFilterMap() {
	fmt.Println(fun.FilterMap[string, int64](func(x int64, _ int) (string, bool) {
		return strconv.FormatInt(x, 10), x%2 == 0
	}, 0, 1, 2))
	// Output: [0 2]
}

func ExampleMapDict() {
	dict := map[int]string{
		0: "zero",
		1: "one",
		2: "two",
	}
	fmt.Println(fun.MapDict(dict, 0, 1, 2))
	// Output: [zero one two]
}

func ExampleMapErr() {
	fmt.Println(fun.MapErr[string, int64](func(x int64, _ int) (string, error) {
		if x%2 == 0 {
			return strconv.FormatInt(x, 10), nil
		}
		return "", errors.New("odd")
	}, 0, 1, 2))
	// Output: [] odd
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
	fun.SortBy(func(s string) string { return s }, slice...)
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
	fun.SortBy(func(s string) string { return s }, slice...)
	fmt.Println(slice)
	// Output: [0=zero 2=two]
}

func ExampleUniq() {
	fmt.Println(fun.Uniq(1, 2, 3, 1, 2))
	// Output: [1 2 3]
}

func ExampleIndex() {
	fmt.Println(fun.Index(func(s string, _ int) bool {
		return strings.HasPrefix(s, "o")
	}, "zero", "one", "two"))
	// Output: one 1 true
}

func ExampleContains() {
	value := "zero"
	fmt.Println(fun.Contains(value, "zero", "one", "two"))
	// Output: true
}

func ExampleSliceToMap() {
	fmt.Println(fun.SliceToMap[int, int](func(x int, _ int) (int, int) {
		return x, x * 10
	}, 0, 1, 2))
	// Output: map[0:0 1:10 2:20]
}

func ExampleCopy() {
	fmt.Println(fun.Copy(1, 2, 3))
	// Output: [1 2 3]
}

func ExampleReverseInplace() {
	xs := []int{1, 2, 3}
	fun.ReverseInplace(xs)
	fmt.Println(xs)
	// Output: [3 2 1]
}

func ExampleSubslice() {
	xs := []int{1, 2, 3, 4, 5}
	fmt.Println(fun.Subslice(1, 4, xs...))
	// Output: [2 3 4]
}

func ExampleChunk() {
	xs := []int{1, 2, 3, 4, 5}
	fmt.Println(fun.Chunk(2, xs...))
	// Output: [[1 2] [3 4] [5]]
}

func TestChunk(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		slice     []int
		chunkSize int
		want      [][]int
	}{
		"even": {
			slice:     []int{1, 2, 3, 4, 5, 6},
			chunkSize: 2,
			want:      [][]int{{1, 2}, {3, 4}, {5, 6}},
		},
		"uneven": {
			slice:     []int{1, 2, 3, 4, 5},
			chunkSize: 2,
			want:      [][]int{{1, 2}, {3, 4}, {5}},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := fun.Chunk(test.chunkSize, test.slice...)
			assert.Equal(t, test.want, got)
		})
	}
}

func ExampleConcatMap() {
	fmt.Println(fun.ConcatMap(func(x int) []int {
		return []int{x, x + 10, x + 100}
	}, 0, 1, 2))
	// Output: [0 10 100 1 11 101 2 12 102]
}

func TestFlatten(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		slices [][]int
		want   []int
	}{
		"multiple": {
			slices: [][]int{{1, 2}, {3}, {4, 5}},
			want:   []int{1, 2, 3, 4, 5},
		},
		"single": {
			slices: [][]int{{1, 2, 3}},
			want:   []int{1, 2, 3},
		},
		"with empty": {
			slices: [][]int{{}, {1}, {}, {2}},
			want:   []int{1, 2},
		},
		"all empty": {
			slices: [][]int{{}, {}},
			want:   []int{},
		},
		"no args": {
			slices: nil,
			want:   []int{},
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			got := fun.Flatten(test.slices...)
			assert.Equal(t, test.want, got)
		})
	}
}

func ExampleAll() {
	fmt.Println(fun.All(func(x int) bool {
		return x%2 == 0
	}, 0, 2, 4))
	// Output: true
}

func ExampleAny() {
	fmt.Println(fun.Any(func(x int) bool {
		return x%2 == 0
	}, 0, 1, 2))
	// Output: true
}

func ExampleSortBy() {
	xs := []int{1, 2, 3, 4, 5}
	fun.SortBy(func(x int) int {
		return -x
	}, xs...)
	fmt.Println(xs)
	// Output: [5 4 3 2 1]
}

func ExampleGroupBy() {
	fmt.Println(fun.GroupBy(func(x int) int {
		return x % 2
	}, 0, 1, 2, 3, 4))
	// Output: map[0:[0 2 4] 1:[1 3]]
}
