# 02 — Type Parameters

This is the syntax every generic function shares:

```go
func First[T any](s []T) T {
```

Read it in three parts:

| Piece         | Name                | Meaning                                                        |
|---------------|---------------------|-----------------------------------------------------------------|
| `[T any]`     | type parameter list | Declares `T` as a placeholder type, constrained to `any`.       |
| `s []T`       | ordinary parameter  | A regular argument, using `T` like any other type.               |
| `T` (return)  | return type         | Also uses `T` — whatever type was plugged in, comes back out.   |

`T` isn't special syntax — it's just a name, like a variable name. You could
call it `Item`, `Elem`, whatever reads clearest. `T`, `K`, `V` are just common
conventions (Type, Key, Value).

## Instantiation: filling in the type parameter

Every time you *call* a generic function, Go has to decide what concrete type
`T` is for that call. This is called **instantiation**, and it happens one of
two ways:

1. **Inferred** — Go looks at the arguments you passed and works it out.
   `First(ints)` → Go sees `ints` is `[]int`, so `T = int`. This is the common
   case and needs no extra syntax.
2. **Explicit** — you write the type yourself: `First[string](words)`. Needed
   when Go has nothing to infer from — for example a function that only
   *returns* `T` and takes no `T`-typed argument.

## `any` vs `comparable`

These are the two built-in constraints:

- **`any`** is just an alias for `interface{}` — "no constraint, could be
  literally anything." Use it when your function doesn't need to do anything
  type-specific with the value (like `First`, which only ever reads or
  returns it).
- **`comparable`** restricts `T` to types that support `==` and `!=`. Use it
  the moment your function needs to compare values, like `Contains` does.
  Trying to use `==` on a plain `any`-constrained `T` is a compile error —
  the constraint is what unlocks which operators you're allowed to use.

## Run it

```sh
go run ./02-type-parameters
```

## Next

[03 — Constraints](../03-constraints/) goes further than `any` and
`comparable` — writing your own constraints, and using the standard library's.
