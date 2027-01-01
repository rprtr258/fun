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

func ExampleSlice_Map() {
	fmt.Println(fun.Slice[int64]{0, 1, 2}.Map[string](func(x int64, _ int) string {
		return strconv.FormatInt(x, 10)
	}))
	// Output: [0 1 2]
}

func TestMap_noIndex(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		slice    fun.Slice[int]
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

			assert.Equal(t, test.expected, test.slice.Map[int](test.f))
		})
	}
}

func ExampleSlice_Filter() {
	fmt.Println(fun.Slice[int64]{0, 1, 2}.Filter(func(x int64, _ int) bool {
		return x%2 == 0
	}))
	// Output: [0 2]
}

func ExampleSlice_FilterMap() {
	fmt.Println(fun.Slice[int64]{0, 1, 2}.FilterMap[string](func(x int64, _ int) (string, bool) {
		return strconv.FormatInt(x, 10), x%2 == 0
	}))
	// Output: [0 2]
}

func ExampleSlice_MapDict() {
	dict := map[int]string{
		0: "zero",
		1: "one",
		2: "two",
	}
	fmt.Println(fun.Slice[int]{0, 1, 2}.MapDict[int, *int](dict))
	// Output: [zero one two]
}

func ExampleSlice_MapErr() {
	fmt.Println(fun.Slice[int64]{0, 1, 2}.MapErr[string](func(x int64, _ int) (string, error) {
		if x%2 == 0 {
			return strconv.FormatInt(x, 10), nil
		}
		return "", errors.New("odd")
	}))
	// Output: [] odd
}

func ExampleSlice_Uniq() {
	fmt.Println(fun.Slice[int]{1, 2, 3, 1, 2}.Uniq[int, *int]())
	// Output: [1 2 3]
}

func ExampleSlice_Index() {
	fmt.Println(fun.Slice[string]{"zero", "one", "two"}.Index(func(s string, _ int) bool {
		return strings.HasPrefix(s, "o")
	}))
	// Output: one 1 true
}

func ExampleSlice_ToMap() {
	fmt.Println(fun.Slice[int]{0, 1, 2}.ToMap[int, int](func(x int, _ int) (int, int) {
		return x, x * 10
	}))
	// Output: map[0:0 1:10 2:20]
}

func ExampleSlice_Reverse() {
	xs := fun.Slice[int]{1, 2, 3}
	xs.Reverse()
	fmt.Println(xs)
	// Output: [3 2 1]
}

func ExampleSlice_Subslice() {
	xs := fun.Slice[int]{1, 2, 3, 4, 5}
	fmt.Println(xs.Subslice(1, 4))
	// Output: [2 3 4]
}

func ExampleSlice_Chunk() {
	xs := fun.Slice[int]{1, 2, 3, 4, 5}
	fmt.Println(xs.Chunk(2))
	// Output: [[1 2] [3 4] [5]]
}

func TestSlice_Chunk(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		slice     fun.Slice[int]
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
			got := test.slice.Chunk(test.chunkSize)
			assert.Equal(t, test.want, got)
		})
	}
}

func ExampleSlice_ConcatMap() {
	fmt.Println(fun.Slice[int]{0, 1, 2}.ConcatMap(func(x int) []int {
		return []int{x, x + 10, x + 100}
	}))
	// Output: [0 10 100 1 11 101 2 12 102]
}

func TestSlice_Flatten(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct {
		slices fun.Slice[[]int]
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

			got := test.slices.Flatten[int, *[]int]()
			assert.Equal(t, test.want, got)
		})
	}
}

func TestSlice_Flatten_named(t *testing.T) {
	t.Parallel()

	assert.Equal(t,
		[]int{1, 2, 3},
		fun.Slice[fun.Slice[int]]{{1, 2}, {3}}.Flatten[int, *fun.Slice[int]]())
	assert.Equal(t,
		[]int{},
		fun.Slice[[]int]{nil}.Flatten[int, *[]int]())
}

func ExampleSlice_All() {
	fmt.Println(fun.Slice[int]{0, 2, 4}.All(func(x int) bool {
		return x%2 == 0
	}))
	// Output: true
}

func ExampleSlice_Any() {
	fmt.Println(fun.Slice[int]{0, 1, 2}.Any(func(x int) bool {
		return x%2 == 0
	}))
	// Output: true
}

func ExampleSlice_SortBy() {
	xs := fun.Slice[int]{1, 2, 3, 4, 5}
	xs.SortBy(func(x int) int {
		return -x
	})
	fmt.Println(xs)
	// Output: [5 4 3 2 1]
}

func ExampleSlice_GroupBy() {
	fmt.Println(fun.Slice[int]{0, 1, 2, 3, 4}.GroupBy(func(x int) int {
		return x % 2
	}))
	// Output: map[0:[0 2 4] 1:[1 3]]
}

func ExampleSlice_Contains() {
	value := "zero"
	fmt.Println(fun.Slice[string]{"zero", "one", "two"}.Contains[string, *string](value))
	// Output: true
}

func TestSubsliceBounds(t *testing.T) {
	t.Parallel()
	xs := fun.Slice[int]{1, 2, 3}
	for _, bounds := range [][2]int{{5, 7}, {-5, -2}, {2, 1}, {1, 1}} {
		if got := xs.Subslice(bounds[0], bounds[1]); len(got) != 0 {
			t.Errorf("Subslice%v = %v, want empty", bounds, got)
		}
	}
	if got := xs.Subslice(-1, 5); len(got) != len(xs) || &got[0] != &xs[0] {
		t.Errorf("expected a view of the full slice, got %v", got)
	}
}
