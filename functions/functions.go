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

   We can pass variables by reference instead of passing by value, which allows us to update
   the original variable not a copy of it.

   Go style in passing by reference is pretty much like C's style.

    func FUNC_NAME(PARAM *DATA_TYPE) {
       // function body
   	}

	call it with:
	FUNC_NAME(&VARIABLE_NAME)
*/

func concat(s1 string, s2 string) string {
	return s1 + s2
}

func add(a, b int, label string) string {
	return fmt.Sprintf("%s: %d", label, a+b)
}

func incrementNumber(num *int) {
	*num++
}

// go can have multiple return values, but we must ignore the one we are not using
func getFullName() (string, string) {
	return "AbdElrhman", "Mohamed"
}

// we can initialize the names of the return values at the function declaration
func getCoords() (x, y int) {
	x = 0
	y = 5
	return // automatically returns x and y
}

func main() {
	name := "AbdElrhman"
	fmt.Println(concat("Happy Birthday ", name))
	fmt.Println(concat("Go, ", "is fantastic!"))

	fmt.Println()
	fmt.Println(add(5, 10, "price"))

	fmt.Println()
	num := 4
	incrementNumber(&num)
	fmt.Printf("Incremented number is: %v\n", num)

	fmt.Println()
	firstName, _ := getFullName()
	fmt.Println(firstName)
}
