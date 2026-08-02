# 01 — Why Generics?

Before Go 1.18, if you wanted a function to work with more than one type,
you had two options — and both had a cost.

## Option A: write one function per type

```go
func SumInts(m map[string]int64) int64 { ... }
func SumFloats(m map[string]float64) float64 { ... }
```

This is what [`legacy.go`](./legacy.go) does. It's simple and type-safe, but it
doesn't scale — add `int32` or `uint` support and you're writing (and testing,
and maintaining) a third near-identical function. This is exactly what the DRY
principle (Don't Repeat Yourself) warns against.

## Option B: write one function using `interface{}` (or `any`)

You *could* write a single `SumAny(m map[string]interface{}) interface{}`, but
inside it you'd have to type-assert every value back to a concrete type before
you could add it — and the compiler can no longer catch a mistake like passing
in a `map[string]string`. You've traded duplication for lost type safety and
runtime panics.

## Option C: generics

```go
func SumNumbers[K comparable, V Number](m map[K]V) V { ... }
```

This is what [`generic.go`](./generic.go) does. `K` and `V` are **type
parameters** — placeholders for real types that get filled in when the
function is called. `Number` is a **constraint**, which lists exactly which
types `V` is allowed to be (`int64` or `float64`). You get:

- **One function** instead of N.
- **Full compile-time type safety** — the compiler rejects a
  `map[string]string`, unlike with `interface{}`.
- **No runtime type assertions** — the actual code inside the function looks
  identical to the non-generic version.

## Run it

```sh
go run ./01-why-generics
```

You'll see both approaches produce the same results — generics don't change
*what* the code does, they change how much of it you have to write and how
safely it's checked.

## Next

[02 — Type Parameters](../02-type-parameters/) breaks down the syntax you just
saw (`[K comparable, V Number]`) piece by piece.
