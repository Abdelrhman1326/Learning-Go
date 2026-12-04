package main

import "fmt"

func main() {
	/*
		for INITIAL; CONDITION; AFTER {
			// do something
		}
	*/

	for i := 0; i < 10; i++ {
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// we are allowed to omit clauses from for loop statements

	cnt := 9
	for ; cnt >= 0; cnt-- {
		fmt.Printf("%d ", cnt)
	}
	cnt++
	fmt.Println()

	for cnt < 10 {
		fmt.Printf("%d ", cnt)
		cnt++
	}
	fmt.Println()

	for i := 0; ; i++ {
		if i > 9 {
			break
		}
		fmt.Printf("%d ", i)
	}
	fmt.Println()

	// go doesn't have a literal reserved word for while loops
	// but we can achieve the same behavior using the for loop (omitting the CONDITION and AFTER clauses)

	condition := true
	for condition {
		fmt.Println("Infinite loop...!")
	}

	// for loop without any clauses is an infinite loop
	done := false
	for {
		// do something
		if done {
			break
		}
	}

	// we can use the continue and break keywords in Go loops
}
