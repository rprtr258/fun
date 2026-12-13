package iter_test

import (
	"os"
	"reflect"
	"testing"

	"github.com/rprtr258/assert"

	"github.com/rprtr258/fun/iter"
)

func TestMain(m *testing.M) {
	assert.Fuse(m)
	os.Exit(m.Run())
}

func assertStream[T any](t *testing.T, s iter.Seq[T], expected []T) {
	t.Helper()
	assert.Equal(t, expected, s.Slice())
}

var (
	nats   = iter.FromGenerator(0, func(s int) int { return s + 1 })
	nats10 = iter.FromMany(0, 1, 2, 3, 4, 5, 6, 7, 8, 9)
	mul2   = func(i int) int { return i * 2 }
	isEven = func(i int) bool { return i%2 == 0 }
)

func TestStream(t *testing.T) {
	t.Parallel()

	assertStream(t, iter.FromMany(10, 11, 12).Map(mul2), []int{20, 22, 24})
}

func TestGenerate(t *testing.T) {
	t.Parallel()

	powers2 := iter.FromGenerator(1, mul2)

	a, ok := powers2.Head()
	assert.Assert(t, ok && a == 1)

	b, ok := powers2.Skip(9).Head()
	assert.Assert(t, ok && b == 512)
}

func TestRepeat(t *testing.T) {
	t.Parallel()

	assertStream(t, iter.FromMany(0, 1, 2).Repeat().Take(7), []int{
		0, 1, 2,
		0, 1, 2,
		0,
	})
}

func TestNats10(t *testing.T) {
	t.Parallel()

	assertStream(t, nats10, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9})
}

func TestSum(t *testing.T) {
	t.Parallel()

	sum := nats10.Sum[int, *int]()
	assert.Equal(t, 45, sum)

	sum2 := iter.FromMany("a", "b", "c").Sum[string, *string]()
	assert.Equal(t, "abc", sum2)
}

func TestFlatMap(t *testing.T) {
	t.Parallel()

	nats3 := iter.Seq[int](func(yield func(int) bool) {
		_ = !yield(0) || !yield(1) || !yield(2)
	})
	assertStream(t, nats3.FlatMap(func(i int) iter.Seq[int] {
		return func(yield func(int) bool) {
			_ = !yield(i*3) || !yield(i*4) || !yield(i*5)
		}
	}), []int{
		0, 0, 0,
		3, 4, 5,
		6, 8, 10,
	})
}

func TestFlatMap2(t *testing.T) {
	t.Parallel()

	floatsNested := nats10.FlatMap(func(i int) iter.Seq[float32] {
		return iter.FromMany(float32(i), float32(2*i))
	})
	floats := floatsNested.Sum[float32, *float32]()
	assert.Equal(t, float32(45+45*2), floats)
}

func TestChunks(t *testing.T) {
	t.Parallel()

	// chunks cant be retained which doesnt allow to use assertStream
	i := 0
	nats.Take(19).Chunked(10)(func(chunk []int) bool {
		switch i {
		case 0:
			assert.Equal(t, []int{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}, chunk)
		case 1:
			assert.Equal(t, []int{10, 11, 12, 13, 14, 15, 16, 17, 18}, chunk)
		default:
			t.Error("unexpected chunk")
		}
		i++
		return true
	})
}

func TestForEach(t *testing.T) {
	t.Parallel()

	is := []int{}
	iter.
		FromGenerator(1, mul2).
		Take(5).
		ForEach(func(i int) {
			is = append(is, i)
		})
	assert.Equal(t, []int{1, 2, 4, 8, 16}, is)
}

func TestFilter(t *testing.T) {
	t.Parallel()

	sumEven := nats10.
		Filter(isEven).
		Sum[int, *int]()
	assert.Equal(t, 20, sumEven)
}

func TestUnique(t *testing.T) {
	t.Parallel()

	ints := iter.FromMany(0, 0, 1, 1, 1, 1, 2, 0, 1, 2, 2, 1, 0).Unique[int, *int]().Count()
	assert.Equal(t, 3, ints)
}

func TestGroupBy(t *testing.T) {
	t.Parallel()

	intsGroups := nats10.
		FlatMap(func(i int) iter.Seq[int] {
			return nats10.Map(func(j int) int { return i + j })
		}).
		Group(func(i int) int { return i })
	assert.Equal(t, 19, len(intsGroups))
	for k, as := range intsGroups {
		assert.Equal(t, k, as[0])
	}
}

func TestGrouped(t *testing.T) {
	t.Parallel()

	/* chunks by 3, taking first 3 chunks:
	[0, 1, 2] <-
	[3, 4, 5] <-
	[6, 7, 8] <-
	[9]
	*/
	s := nats10.
		Chunked(3).
		Map(func(chunk []int) []int {
			return append([]int(nil), chunk...)
		})
	assertStream(t, s, [][]int{
		{0, 1, 2},
		{3, 4, 5},
		{6, 7, 8},
		{9},
	})
}

func TestGroupByMapCount(t *testing.T) {
	t.Parallel()

	counter := nats10.ToCounterBy(isEven)
	assert.Equal(t, 5, counter[false])
	assert.Equal(t, 5, counter[true])
}

func TestChain(t *testing.T) {
	t.Parallel()

	got := iter.Concat(
		iter.FromMany(1, 2),
		iter.FromMany(3, 4, 5),
		iter.FromMany(6),
	).Slice()
	assert.Equal(t, []int{1, 2, 3, 4, 5, 6}, got)
}

func TestFlatten(t *testing.T) {
	t.Parallel()

	got := iter.FromMany([]iter.Seq[int]{
		iter.FromMany(1, 2),
		iter.FromMany(3, 4, 5),
		iter.FromMany(6),
	}...).Flatten[int, *iter.Seq[int]]().Slice()
	assert.Equal(t, []int{1, 2, 3, 4, 5, 6}, got)
}

func TestIntersperse(t *testing.T) {
	t.Parallel()

	got := iter.FromMany(1, 2, 3, 4, 5).Intersperse(0).Slice()
	assert.Assert(t, reflect.DeepEqual([]int{1, 0, 2, 0, 3, 0, 4, 0, 5}, got))
}

func TestIntersperseEmpty(t *testing.T) {
	t.Parallel()

	got := iter.FromMany[int]().Intersperse(0).Slice()
	assert.Equal(t, []int(nil), got)
}

func TestIntersperseTwoElems(t *testing.T) {
	t.Parallel()

	got := iter.FromMany(1, 2).Intersperse(0).Slice()
	assert.Equal(t, []int{1, 0, 2}, got)
}

func TestSkip(t *testing.T) {
	t.Parallel()

	assertStream(t, iter.FromMany(1, 2, 3).Skip(2), []int{3})
}

func TestSkipToEmpty(t *testing.T) {
	t.Parallel()

	got := iter.FromMany(1, 2, 3).Skip(100).Slice()
	assert.Assert(t, reflect.DeepEqual([]int(nil), got))
}

func TestFind(t *testing.T) {
	t.Parallel()

	got, ok := iter.
		FromMany(1, 2, 3, 4, 5).
		Find(func(x int) bool { return x%4 == 0 })
	assert.Assert(t, ok && got == 4)
}

func TestFindNotFound(t *testing.T) {
	t.Parallel()

	_, ok := iter.
		FromMany(1, 2, 3).
		Find(func(x int) bool { return x%4 == 0 })
	assert.False(t, ok)
}

func TestTakeWhile(t *testing.T) {
	t.Parallel()

	stream := iter.
		FromMany(2, 4, 6, 7, 8).
		TakeWhile(func(x int) bool { return x%2 == 0 })
	assertStream(t, stream, []int{2, 4, 6})
}

func TestFilterMap(t *testing.T) {
	t.Parallel()

	got := iter.
		FromMany(2, 4, 6, 7, 8).
		MapFilter(func(x int) (int, bool) {
			return x / 2, x%2 == 0
		}).
		Slice()
	assert.Equal(t, []int{1, 2, 3, 4}, got)
}

func TestPaged(t *testing.T) {
	t.Parallel()

	assertStream(t, iter.FromMany(
		[]int{1, 2, 3},
		[]int{4, 5, 6},
		[]int{7},
	).Paged[int, *[]int](), []int{1, 2, 3, 4, 5, 6, 7})
}

func TestRange(t *testing.T) {
	t.Parallel()

	assertStream(t, iter.FromRange(0, 10, 3), []int{0, 3, 6, 9})
}

func TestNewStream(t *testing.T) {
	t.Parallel()

	assertStream(t, iter.FromInfiniteGenerator(func(yield func(int)) {
		yield(1)
		yield(2)
		yield(3)
		for i := 4; i <= 9; i++ {
			yield(i)
		}
	}), []int{1, 2, 3, 4, 5, 6, 7, 8, 9})
}

func TestCount_lenToSlice(t *testing.T) {
	t.Parallel()

	for i := range 100 {
		arr := [100]struct{}{}
		seq1 := iter.FromMany(arr[:i]...)
		seq2 := iter.FromMany(arr[:i]...)
		assert.Equal(t, seq1.Count(), len(seq2.Slice()))
	}
}
