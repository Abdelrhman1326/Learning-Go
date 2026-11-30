package main

import "fmt"

/*
   func FUNC_NAME(PARAMETER DATA_TYPE) RETURN_TYPE {
       // function body
   }

   When consecutive parameters share a type, you can write the type once:

   func FUNC_NAME(PARAM1, PARAM2 DATA_TYPE, PARAM3 OTHER_TYPE) RETURN_TYPE {
       // function body
   }

*/

func concat(s1 string, s2 string) string {
	return s1 + s2
}

func add(a, b int, label string) string {
	return fmt.Sprintf("%s: %d", label, a+b)
}

func main() {
	name := "AbdElrhman"
	fmt.Println(concat("Happy Birthday ", name))
	fmt.Println(concat("Go, ", "is fantastic!"))

	fmt.Println()
	fmt.Println(add(5, 10, "price"))
}
