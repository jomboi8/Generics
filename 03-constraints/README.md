# 03 — Constraints

A constraint is just an interface that lists which types are legal for a type
parameter — and, because Go knows exactly which types those are, it also
knows which operators (`+`, `==`, `<`, ...) are safe to allow inside the
function body.

## Built-in constraints

- **`any`** — no restriction at all (alias for `interface{}`).
- **`comparable`** — restricted to types supporting `==` / `!=`.

Covered already in [02](../02-type-parameters/). This folder covers the rest.

## Custom constraints: unions with `|`

```go
type Number interface {
	int | int64 | float64
}
```

This says "a type satisfies `Number` if it's exactly `int`, `int64`, or
`float64`." Inside `Sum[T Number]`, the compiler knows every possible `T` in
that list supports `+`, so `total += v` is allowed. Try adding `string` to
that union and `+=` would still compile (strings support `+`), but adding
`bool` would not — the constraint is what makes the compiler check this for
you at every call site, not just inside the function.

## The `~` (approximation / tilde) element

```go
type Score int

type FlexibleNumber interface {
	~int | ~int64 | ~float64
}
```

`~int` means "int, or any named type whose **underlying type** is int." Go
lets you define new named types based on existing ones (`type Score int`),
and without `~`, a constraint listing `int` would reject `Score` outright,
even though it behaves like an int in every way. `~int` fixes that. Rule of
thumb: if you're writing a constraint for a library that others might apply
to their own named types, prefer `~` over the bare type.

## Standard library constraints: `cmp.Ordered`

Go's standard library ships a ready-made constraint for "supports ordering
operators" (`< <= > >=`) in the `cmp` package (Go 1.21+):

```go
func Max[T cmp.Ordered](a, b T) T { ... }
```

`cmp.Ordered` covers all integer types, all float types, and `string`. Before
Go 1.21 this constraint lived in the third-party
`golang.org/x/exp/constraints` package — if you see that import in older
code, `cmp.Ordered` (or `slices`/`maps` in the standard library) is its modern
replacement.

## Run it

```sh
go run ./03-constraints
```

## Next

[04 — Generic Structs](../04-generic-structs/) applies type parameters to
*types*, not just functions.
