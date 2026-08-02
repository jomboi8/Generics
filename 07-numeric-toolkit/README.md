# 07 — Numeric Toolkit

A last, practical example that combines everything from
[03 — Constraints](../03-constraints/): picking the *right* constraint for
what a function actually needs, not just the first one that compiles.

## `Min` / `Max` — only need ordering

```go
func Min[T cmp.Ordered](a, b T) T
```

Comparing two values with `<` or `>` doesn't require arithmetic, so the
standard library's `cmp.Ordered` (ints, floats, and strings) is exactly
enough. This also means `Min("apple", "banana")` legitimately works — string
comparison is ordering, same as number comparison.

## `Sum` / `Average` — need arithmetic, not just ordering

```go
type Number interface {
	~int | ~int8 | ~int16 | ~int32 | ~int64 |
		~uint | ~uint8 | ~uint16 | ~uint32 | ~uint64 |
		~float32 | ~float64
}

func Sum[T Number](s []T) T
```

`Sum` needs `+=`, which `cmp.Ordered` would technically also allow (`string`
supports `+` for concatenation) — but "summing" a slice of strings would
silently mean "concatenate them," which isn't what a function called `Sum`
should promise its callers. Writing a dedicated `Number` constraint —
without `string` — makes the API say what it means. This is the same
`~` (approximation element) idea from [03](../03-constraints/): using `~int`
instead of `int` lets any named integer type (like a custom `type Celsius
int`) use `Sum` too.

**Takeaway:** a constraint is part of your function's documentation. Picking
the narrowest one that still lets the body compile tells callers exactly
what guarantee they're getting — and rules out misuse the compiler can catch
for you.

## Run it

```sh
go run ./07-numeric-toolkit
```

## Where to go from here

You've now covered why generics exist, the core syntax, constraints
(built-in, custom, and standard library), generic types with methods, and
two families of genuinely reusable generic code (functional slice helpers,
containers). From here, the best next step is to go looking for the
`interface{}`/`any` + type-switch code in your own projects and ask whether
generics would make it simpler and safer.
