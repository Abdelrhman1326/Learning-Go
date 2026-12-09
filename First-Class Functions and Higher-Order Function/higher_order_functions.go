package main

import "fmt"

// takes numeric values to perform operation on and the first class function to handle the operations
func arithmetic(operation func(int, int) int, nums ...int) int {
	result := nums[0]
	for _, num := range nums[1:] {
		result = operation(result, num)
	}
	return result
}

func mul(a, b int) int {
	return a * b
}

func add(a, b int) int {
	return a + b
}

func subtract(a, b int) int {
	return a - b
}

// takes a function (operation; it takes two ints and return one int) and return a function (that takes one int and returns one)
func selfMath(operation func(int, int) int) func(int) int {
	return func(n int) int { // anonymous function that takes one argument and calls operation with n on the two arguments
		return operation(n, n)
	}
}

func main() {
	// a higher order function is a function that takes another function as an input
	// a first class function is a function that is treated as a variable

	ans1 := arithmetic(mul, 1, 2, 3, 4, 5)
	ans2 := arithmetic(add, 1, 2, 3, 4, 5)
	ans3 := arithmetic(subtract, 1, 2, 3, 4, 5)
	fmt.Println(ans1, ans2, ans3)

	// Currying
	// function currying is the practice of writing function that takes a function as an input and returns a new function
	squareFunc := selfMath(mul)
	doubleFunc := selfMath(add)

	fmt.Println(squareFunc(5)) // 5 pow 5 // 3125
	fmt.Println(doubleFunc(5)) // 5 mul 5 // 25
}
