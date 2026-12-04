# Type Inference

Go can figure out a variable's type from the value you give it, so you don't have to write the type yourself.

## Three ways to declare a variable

```go
var a int = 5   // explicit type
var b = 5       // type inferred (int)
c := 5          // short form, type inferred (int)
```

All three create an `int`. The compiler looks at the value on the right side and decides the type.

## `var b = 5` vs `b := 5`

Both declare `b` as an `int` with the value 5, but they differ in where they're allowed and what they can do.

| | `var b = 5` | `b := 5` |
|---|---|---|
| Inside functions | yes | yes |
| Package level (outside functions) | yes | no |
| Can declare without a value | yes (`var b int`) | no, needs a value |
| Can choose a different type | yes (`var b float64 = 5`) | no, type is always inferred |
| Can reuse existing variables | no | yes, if at least one is new |

```go
var config = "prod"    // OK at package level
count := 0             // ERROR outside a function

func main() {
    x := 1             // OK
}
```

```go
num, err := toNumber("42")
other, err := toNumber("7")      // OK: other is new, err is just assigned
```

```go
var num, err = toNumber("42")
var other, err = toNumber("7")   // ERROR: err redeclared
```

**Which to use:** inside functions with an initial value, use `:=` (shorter). Use `var` for zero values (`var count int`), a specific type, or package-level variables.

## What type does Go pick?

| Value     | Inferred type  |
|-----------|----------------|
| `5`       | `int`          |
| `3.14`    | `float64`      |
| `"hello"` | `string`       |
| `true`    | `bool`         |
| `'a'`     | `rune` (int32) |
| `2 + 3i`  | `complex128`   |

```go
x := 42        // int
y := 3.14      // float64
z := "hi"      // string
fmt.Printf("%T %T %T\n", x, y, z)   // int float64 string
```

`%T` prints the type of a value, so it's handy for checking what Go inferred.

## `:=` rules

- `:=` is only allowed **inside functions**. Outside a function, use `var`.
- `:=` **declares** a variable; `=` only **assigns** to an existing one.
- With multiple variables, at least **one must be new**.
- Inside a new block (`if`, `for`), `:=` creates a new variable (shadowing).

```go
x := 5       // declare
x = 10       // assign
x := 20      // ERROR: no new variables on left side
```

## The type is fixed after inference

Inference happens once, at declaration. After that the variable keeps its type forever:

```go
x := 5
x = "hello"  // ERROR: cannot use "hello" as int
```

Go is statically typed. Inference just saves you from writing the type.

## When to write the type explicitly

Use `var name Type` when you want a different type than the default:

```go
var f float64 = 5    // 5 would be int by default, this makes it float64
var small int8 = 5
var count int        // no value: gets the zero value (0)
```

## Untyped constants

A constant like `5` has no fixed type until it's used, so it adapts:

```go
var a float64 = 5   // OK, 5 becomes 5.0
var b int8 = 5      // OK
c := 5              // no context, so defaults to int
```

## Receiving function return values

A function's return values can go into variables you declared with an **explicit type**, not only into ones created by `:=`.

```go
func toNumber(text string) (int, error) {
    return strconv.Atoi(text)
}

func main() {
    // 1. inferred: the types come from the function
    num, err := toNumber("42")
    fmt.Println(num, err)

    // 2. explicit: declare first, then assign with =
    var n int
    var e error
    n, e = toNumber("42")
    fmt.Println(n, e)

    // 3. mixed: m already exists, only e2 is new
    var m int
    m, e2 := toNumber("42")
    fmt.Println(m, e2)
}
```

### Rules

- The variable's type must match the type the function returns (or be assignable to it).
- Use `=` (not `:=`) when the variables already exist.
- The order matters: the first return value goes to the first variable, and so on.

Example of a type mismatch:

```go
var f float64
f, err = toNumber("42")   // ERROR: cannot use int value as float64
```

### Number of variables must match

```go
func one() int          { return 5 }
func two() (int, error) { return 5, nil }

var a int = one()   // OK: 1 value into 1 variable
var b int = two()   // ERROR: assignment mismatch: 1 variable but two() returns 2 values
```

### Why one variable can't receive two return values

A function returning `(int, error)` gives back **two separate values**, not one bundle. Go has no tuple type to hold them in a single variable, and it never silently drops a value (especially an `error`).

```go
n, e := two()   // OK: receive both
n, _ := two()   // OK: explicitly ignore one
```

### Ignoring a value

Use `_` for a return value you don't need. This makes the decision visible in the code:

```go
num, _ := toNumber("42")   // ignore the error (not recommended)
```

### An interface-typed variable also works

`error` is an interface, so a variable of type `error` can hold any concrete error type:

```go
var err error
_, err = findUser()   // findUser returns a UserError inside an error, fine
```

### Different explicit types in one line: not allowed

`var` has only one type slot per line, shared by all names:

```go
var number int, err error = call()          // ERROR: syntax error
var number int, var err error = call()      // ERROR: syntax error
var number, err int = call()                // ERROR: err would be int
```

Valid options:

```go
var number, err = call()   // inferred (int, error)

var (                      // explicit, different types
    number int
    err    error
)
number, err = call()
```

## Summary

- Use `:=` for most local variables.
- Use `var x Type` when you need a specific type or a zero value.
- Default types: `int`, `float64`, `string`, `bool`.
- Return values can be received with `:=` (inferred) or with `=` into variables declared earlier with explicit types.
- The number of variables must match the number of return values. Use `_` to ignore one.
- Inference never makes Go dynamic: the type is decided at compile time and can't change.