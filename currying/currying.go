package main

import "fmt"

func mul(a, b int) int {
	return a * b
}

func add(a, b int) int {
	return a + b
}

// takes a function (operation; it takes two ints and return one int) and return a function (that takes one int and returns one)
func selfMath(operation func(int, int) int) func(int) int {
	return func(n int) int { // anonymous function that takes one argument and calls operation with n on the two arguments
		return operation(n, n)
	}
}

func main() {
	// Currying
	// function currying is the practice of writing function that takes a function as an input and returns a new function
	squareFunc := selfMath(mul)
	doubleFunc := selfMath(add)

	fmt.Println(squareFunc(5)) // 5 pow 5 // 3125
	fmt.Println(doubleFunc(5)) // 5 mul 5 // 25
}
