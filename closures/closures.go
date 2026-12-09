package main

import "fmt"

func concatter() func(string) string {
	doc := "" // This variable is captured by the returned closure.

	return func(word string) string {
		doc += word + " "
		return doc
	}
}

func main() {
	// CLOSURES:
	// A closure is a function that references variables from outside its own function body.
	// It can both access and modify those captured variables.

	// VARIABLE LIFETIME:
	// Normally, local variables belong to the function that declares them.
	// However, when concatter() returns, the returned function still needs doc.
	// Go therefore keeps the captured variable alive beyond concatter()'s execution.
	// Typically, doc escapes to the heap instead of remaining solely in concatter's stack frame.

	// IMPORTANT:
	// Every time we call the returned function, it accesses and modifies
	// the SAME captured doc variable. It does not create a new one.

	concat := concatter()

	fmt.Println(concat("Go"))    // Go
	fmt.Println(concat("says"))  // Go says
	fmt.Println(concat("hello")) // Go says hello
	fmt.Println(concat("world")) // Go says hello world

	// we can assign concat to nil if we no longer need to use the closure
	// or if we want to assign a new instance to the variable
	concat = nil
	fmt.Println()

	concat = concatter()
	fmt.Println(concat("Hi"))       // Hi
	fmt.Println(concat("this"))     // Hi this
	fmt.Println(concat("is"))       // Hi this is
	fmt.Println(concat("a"))        // Hi this is a
	fmt.Println(concat("new"))      // Hi this is a new
	fmt.Println(concat("instance")) // Hi this is a new instance
}
