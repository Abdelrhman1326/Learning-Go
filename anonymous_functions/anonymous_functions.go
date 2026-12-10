package main

import "fmt"

func apply(a, b int, op func(int, int) int) int {
	return op(a, b)
}

func multiplier(factor int) func(int) int {
	return func(n int) int { // Closure function
		return n * factor
	}
}

func main() {
	// ANONYMOUS FUNCTIONS:
	// An anonymous function is a function with no name.
	// It is declared inline with func(...) { ... } and can be used immediately,
	// stored in a variable, passed as an argument, or returned from another function.

	// 1. store it in a variable and call it like a normal function
	greet := func(name string) {
		fmt.Println("Hello,", name)
	}
	greet("Go") // Hello, Go

	fmt.Println()

	// 2. call it immediately after declaring it (IIFE)
	func() {
		fmt.Println("I run right away")
	}() // I run right away

	// Note: IIFE means Immediately Invoked Function Expression.

	fmt.Println()

	// 3. pass it directly as an argument (no need for a named helper)
	result := apply(5, 3, func(a, b int) int {
		return a * b
	})
	fmt.Println("5 * 3 =", result) // 5 * 3 = 15

	fmt.Println()

	// 4. return it from another function (this is the base of closures)
	double := multiplier(2)
	fmt.Println("double 7 =", double(7)) // double 7 = 14
}
