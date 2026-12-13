[![Go Reference](https://pkg.go.dev/badge/github.com/rprtr258/fun.svg)](https://pkg.go.dev/github.com/rprtr258/fun)

# fun

Functional utilities for Go: chainable slice and map operations, lazy iterators, `Option`/`Result` types, and composable JSON decoders.

The package grew out of [samber/lo](https://github.com/samber/lo)-style helpers reworked around the [Go iterator proposal](https://github.com/golang/go/issues/61897). Instead of free functions over built-in slices, most operations are methods on thin generic wrappers (`Slice[T]`, `Map[K, V]`, `iter.Seq[T]`), so pipelines read left-to-right and interoperate with plain `[]T`, `map[K]V`, and `iter.Seq` at zero cost. Channel/pipes/concurrency utilities are out of scope on purpose.

## Highlights

- **Iterators.** `fun/iter` defines `Seq[T]`/`Seq2[K, V]` over the standard library `iter.Seq`/`iter.Seq2` with fluent methods: `Map`, `Filter`, `FlatMap`, `Flatten`, `Chunked`, `Merge`, `Take`/`Skip`, `Intersperse`, `Repeat`, and more. Constructors cover ranges, generators, infinite streams, and pull-style sources.
- **Option & Result.** `Option[T]` and `Result[T]` carry JSON marshaling, `sql.Null*` conversions, and `Map`/`FlatMap`/`Or`/`OrDefault` methods.
- **Elm-style JSON decoders.** `fun/exp/json` provides composable `Decoder[T]` values (`Field`, `At`, `OneOf`, `List`, `Map2`/`Map3`/... combinators, ...) for decoding arbitrary JSON shapes without reflection.
- **Control flow.** `IF`, lazy `If`/`ElseIf`/`Else` chains, pure `Switch`, plus `Cond`, `Pipe`, `Clamp`, `MinBy`, `MaxBy` helpers.

## Example

```go
evens := fun.Slice[int]{1, 2, 3, 4, 5, 6}.
	Filter(func(x int) bool { return x%2 == 0 }) // []int{2, 4, 6}

total := iter.FromRange(0, 100, 1). // 0, 1, ..., 99
	Map(func(x int) int { return x * x }).
	Filter(func(x int) bool { return x%2 == 0 }).
	Reduce(0, func(acc, x int) int { return acc + x }) // 161700

first5 := iter.FromGenerator(1, func(x int) int { return x + 1 }).
	Take(5).
	Slice() // [1 2 3 4 5]

name := fun.FromMapGet(map[string]int{"a": 1}, "b").OrDefault(42) // 42

n, err := fun.Try(func() (int, error) { return strconv.Atoi("42") }).
	Map(func(x int) int { return x + 10 }).
	Unpack() // 52, nil
```

## Packages

| Import path | Provides |
| --- | --- |
| `github.com/rprtr258/fun` | `Slice[T]`/`Map[K, V]` method wrappers, `Option[T]`, `Result[T]`, `Pair[K, V]`, constraints (`RealNumber`, `Number`, `Addable`), control flow and misc helpers |
| `github.com/rprtr258/fun/iter` | `Seq[T]`/`Seq2[K, V]` iterator types with constructors, combinators, and consumers |
| `github.com/rprtr258/fun/text` | Streaming read/write of text: byte chunks, separators, lines |
| `github.com/rprtr258/fun/exp/json` | Elm-inspired composable JSON decoders |
| `github.com/rprtr258/fun/exp/zun` | Zero-allocation core routines used by the root package |

## Getting started

```sh
go get github.com/rprtr258/fun
```

### Slices and maps

`Slice[T]` and `Map[K, V]` are defined types over the built-ins, so converting to and from plain `[]T`/`map[K]V` is free.

```go
dict := fun.Map[string, int]{"a": 1, "b": 2}
fmt.Println(dict.Keys())                                             // [a b]
fmt.Println(dict.ToSlice(func(k string, v int) string {              // [a1 b2]
	return k + strconv.Itoa(v)
}))

uniq := fun.Slice[[]int]{{1, 2}, {2, 3}}.
	Flatten[int, *[]int]().
	Uniq[int, *int]() // fun.Slice[int]{1, 2, 3}
```

Available slice methods include `Map`, `Filter`, `FilterMap`, `MapErr`, `MapDict`, `Uniq`, `Index`, `ToMap`, `Reverse`, `Subslice`, `Chunk`, `ConcatMap`, `Flatten`, `All`, `Any`, `SortBy`, `GroupBy`, `Contains`; map methods include `Keys`, `Values`, `Entries`, `FindKeyBy`, `Has`, `ToSlice`, `FilterToSlice`, `Merge`, `MergeFunc`, `Plus`.

### Iterators

`iter.Seq[T]` and `iter.Seq2[K, V]` are defined types over the standard library `iter.Seq`/`iter.Seq2`, so any standard iterator converts with `iter.Seq[int](s)` and works with `for range`.

```go
// Infinite stream, lazily evaluated
for x := range iter.FromGenerator(1, func(x int) int { return x * 2 }).Take(8) {
	fmt.Println(x) // 1 2 4 8 16 32 64 128
}

for i, r := range iter.FromString("hi") { // Seq2[int, rune]
	fmt.Println(i, r) // 0 104, 1 105
}
```

Constructors: `FromInt`, `FromRange`, `FromGenerator`, `FromInfiniteGenerator`, `FromPullFunc`, `FromString`, `FromMany`. Consumers: `ForEach`, `Head`, `Find`, `Reduce`, `Sum`, `Count`, `Group`, `GroupAggregate`, `ToCounter`/`ToCounterBy`, `ToSet`, `Any`, `All`, `Pull`, `Slice`, `Keys`, `Values`.

### Option and Result

```go
opt := fun.FromPtr[int](nil) // Option[int], invalid
fmt.Println(opt)             // None

res := fun.Try(func() (int, error) { return strconv.Atoi("not a number") })
fmt.Println(res) // Err(strconv.Atoi: parsing "not a number": invalid syntax)
```

`Option` constructors: `Valid`, `Invalid`, `Optional`, `FromPtr`, `FromSliceGet`, `FromMapGet`, `FromSqlNull*` for all `sql.Null` types. `Result` constructors: `Ok`, `Err`, `Try`. Both support `Unpack`, `Unwrap`, `Or`, `OrDefault`, `Map`, `FlatMap`; `Result` additionally has `Wrap`, `Wrapf`, `ReifyErr`, `Get`.

### JSON decoders

```go
type User struct {
	ID    int
	Name  string
	Email string
}

var userDecoder = json.Map3(
	func(id int, name, email string) User { return User{id, name, email} },
	json.Int.Field("id"),
	json.String.Field("name"),
	json.String.Field("email"),
)

u, err := userDecoder.ParseString(`{"id": 123, "name": "Sam", "email": "sam@example.com"}`)
// User{123, "Sam", "sam@example.com"}, nil

users, err := userDecoder.List().ParseString(`[{...}, {...}]`)
```

Primitives (`Int`, `String`, `Bool`, `Float`, `Time`, `Any`), combinators (`Field`, `At`, `Index`, `Optional`, `Option`, `Nullable`, `Dict`, `List`, `OneOf`, `AndThen`, `Map`, `Map2`, `Map3`, `Map4`, `Map5`, `Map8`, `Validate`, `Std`), and `ParseString`/`ParseBytes` entry points.

### Text streams

```go
file, _ := os.Open("data.txt")
for line := range text.ReadLines(file) {
	fmt.Println(line)
}
```

`ReadByteChunks`, `SplitBySeparator`, `ReadLines` for reading; `WriteByteChunks`, `WriteLines`, `MapStringToBytes` for writing.

## Design notes

Operations that accept both `func(T) R` and `func(T, int) R` callbacks declare the constraint

```go
func (slice Slice[T]) Map[R any, F interface {
	func(T) R | func(T, int) R
}](f F) []R
```

so Go cannot infer `R` — pass it explicitly: `slice.Map[string](f)`. The same union-of-callbacks pattern underlies `Filter`, `Index`, and `ToMap`; methods like `Sum`, `Uniq`, or `Flatten` additionally use a pointer-shape constraint (`_ interface{*A; *N}`) that forces fully explicit instantiation: `xs.Sum[int, *int]()`.
