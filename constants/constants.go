package main

import "fmt"

func main() {
	// constants
	// short declaration does not support constants

	// a constant is a value that can never change after it is declared
	const pi = 3.14159       // untyped constant
	const maxUsers int = 100 // typed constant
	// pi = 3.14        // error: cannot assign to a constant

	// multiple constants in a group
	const (
		appName = "LearningGo"
		version = 1
		debug   = false
	)
	fmt.Println(appName, version, debug)

	// constants must be known at compile time (not computed at runtime)
	const secondsInDay = 24 * 60 * 60 // OK: computed by the compiler
	fmt.Println(secondsInDay)         // 86400
	// const now = time.Now()         // error: not a compile-time value

	// untyped constants adapt to the type you use them with
	const limit = 5
	var i int = limit
	var fl float64 = limit // OK: limit is untyped
	fmt.Println(i, fl)

	// typed constants do NOT adapt (they behave like variables)
	const typedLimit int = 5
	// var fl2 float64 = typedLimit        // error: mismatched types
	var fl2 float64 = float64(typedLimit) // OK
	fmt.Println(fl2)

	// iota: auto-incrementing constant, starts at 0 inside a const group
	const (
		Sunday  = iota // 0
		Monday         // 1
		Tuesday        // 2
	)
	fmt.Println(Sunday, Monday, Tuesday) // 0 1 2
}
