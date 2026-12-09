package main

import (
	"fmt"
	"os"
)

func main() {
	// defer is a keyword use to delay the execution of a function to then end of the current function
	defer fmt.Println("c")
	fmt.Println("a")
	fmt.Println("b")
	// fmt.Println("c") actual execution place will be here

	// Why is this actually useful?
	// It's good practice to schedule cleanup (destructor) operations immediately after
	// acquiring a resource (calling its constructor).
	// However, executing the cleanup function immediately would defeat the purpose
	// of acquiring the resource, since we still need to use it.
	// Instead, we use `defer` to postpone the cleanup operation until the surrounding
	// function finishes executing, ensuring that resources are properly released.

	// Example:
	file, err := os.Open("data.txt") // open a file for reading
	if err != nil {
		return
	}
	defer file.Close() // close the file at the end of the function

	// Work with the file... // we can work with the file here although we called Close()
}
