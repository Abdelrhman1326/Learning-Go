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

func main() {
	// a higher order function is a function that takes another function as an input
	// a first class function is a function that is treated as a variable

	ans1 := arithmetic(mul, 1, 2, 3, 4, 5)
	ans2 := arithmetic(add, 1, 2, 3, 4, 5)
	ans3 := arithmetic(subtract, 1, 2, 3, 4, 5)
	fmt.Println(ans1, ans2, ans3)
}
