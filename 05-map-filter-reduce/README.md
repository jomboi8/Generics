# 05 — Map, Filter, Reduce

This is the pattern where generics stop being an abstract language feature
and start being genuinely useful day-to-day: writing one `Map`, `Filter`, and
`Reduce` that work on a slice of *anything*, instead of hand-rolling a `for`
loop every time.

## Map — transform each element

```go
func Map[T, U any](s []T, f func(T) U) []U
```

Two independent type parameters: `T` is what you start with, `U` is what you
end up with. They're allowed to be the same type (doubling ints) or
completely different (turning ints into strings) — see both in
[`main.go`](./main.go).

## Filter — keep some elements

```go
func Filter[T any](s []T, keep func(T) bool) []T
```

Only one type parameter, because filtering never changes what an element
*is* — it only decides whether it survives. `keep` is a **predicate**: a
function returning `bool`.

## Reduce — combine into one value

```go
func Reduce[T, U any](s []T, initial U, f func(acc U, v T) U) U
```

Walks the slice once, carrying an accumulator (`acc`) of type `U`, combining
it with each element (`T`) via `f`. Summing a slice of ints is a `Reduce`
where `T` and `U` happen to both be `int` — but you could just as easily
reduce a `[]int` down into a `string` (building a comma-separated list) or a
`map[int]bool`.

## A note on the standard library

Go's `slices` package (standard library, 1.21+) already provides generic
helpers like `slices.Contains`, `slices.Sort`, and `slices.Index` — reach for
those instead of reinventing them. It does **not** provide `Map`/`Filter`/
`Reduce` as of this writing, which is exactly why they're worth understanding
and keeping in your own toolkit.

## Run it

```sh
go run ./05-map-filter-reduce
```

## Next

[06 — Data Structures](../06-data-structures/) uses generics to build
reusable containers (a stack, a set) instead of reusable slice operations.
