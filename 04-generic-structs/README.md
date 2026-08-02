# 04 — Generic Structs

Type parameters aren't just for functions — a struct can have them too:

```go
type Pair[K, V any] struct {
	Key   K
	Value V
}
```

`Pair` isn't a real type by itself; it's a **template** for a type. `Pair[string, int]`
is a real type, and so is `Pair[int, bool]` — each instantiation is distinct.

## Instantiating a generic struct

```go
p := Pair[string, int]{Key: "age", Value: 30}
```

You have to spell out the type arguments here (`[string, int]`) because
there's no function call for Go to infer them from — you're building a
struct literal directly.

Compare that to `NewBox("hello")` in [`main.go`](./main.go): `NewBox` is a
regular generic *function* that returns a `*Box[T]`, so Go can infer `T` from
the argument you pass it, same as any other generic function call from
[02](../02-type-parameters/). Wrapping struct construction in a constructor
function like this is a common pattern precisely because it lets callers
skip the explicit type arguments.

## Methods on generic types

```go
func (p Pair[K, V]) String() string {
	return fmt.Sprintf("%v=%v", p.Key, p.Value)
}
```

The receiver must restate the type's parameters: `Pair[K, V]`, not just
`Pair`. Think of `K` and `V` here as names bound to whatever concrete types
the particular `Pair` value was built with — the method body uses them the
same way a generic function uses its own type parameters.

**Gotcha worth knowing**: a method can never add type parameters beyond the
ones its receiver already has. `func (p Pair[K, V]) Convert[U any]() U` is
illegal — if you need a genuinely new type parameter, it has to be a
free-standing function, not a method.

## Run it

```sh
go run ./04-generic-structs
```

## Next

[05 — Map, Filter, Reduce](../05-map-filter-reduce/) puts generic functions
to work on slices, the pattern you'll reach for constantly in real code.
