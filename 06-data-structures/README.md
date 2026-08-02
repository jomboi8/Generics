# 06 — Data Structures

Before generics, a reusable stack or set in Go meant either writing one per
type (`IntStack`, `StringStack`, ...) or storing `interface{}` and type-
asserting on every read. Generics let you write the container exactly once.

## Stack — needs only `any`

```go
type Stack[T any] struct {
	items []T
}
```

`Stack` never compares two `T` values to each other — it only pushes and
pops them — so `any` is enough. This is worth noticing as a general rule:
**let the constraint match what the code actually does**, not more than
that. Reaching for `comparable` "just in case" would needlessly stop people
from using your `Stack` with a type that isn't comparable (e.g. a struct
containing a slice or a map, or a struct containing a `Stack` itself, so long as they don't need equality checks).

## Set — needs `comparable`

```go
type Set[T comparable] struct {
	items map[T]struct{}
}
```

`Set` stores its elements as map keys (`map[T]struct{}` — the classic
zero-memory-cost "set of keys" trick in Go). Map keys must be comparable, so
`T comparable` isn't a style choice here, it's required: the code wouldn't
compile without it.

## Run it

```sh
go run ./06-data-structures
```

## Next

[07 — Numeric Toolkit](../07-numeric-toolkit/) ties generic functions and
constraints together into a small, genuinely reusable Min/Max/Sum/Average
library.
