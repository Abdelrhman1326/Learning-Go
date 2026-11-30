package main

import "fmt"

func main() {
	// type casting (conversion): Go never converts types automatically,
	// you must write the conversion yourself: T(value)

	// int to float
	x := 7
	f := float64(x) // 7.0
	fmt.Printf("%v is %T\n", f, f)

	// float to int (truncates, does not round)
	price := 3.99
	n := int(price) // 3
	fmt.Println(n)

	// mixing types does not compile
	var a int = 5
	var b int64 = 10
	// sum := a + b        // error: mismatched types int and int64
	sum := int64(a) + b // OK
	fmt.Println(sum)

	// integer division: convert BEFORE dividing
	num1, num2 := 7, 2
	fmt.Println(num1 / num2)                   // 3 (integer division)
	fmt.Println(float64(num1) / float64(num2)) // 3.5

	// converting to a smaller type can overflow
	var big int = 300
	small := uint8(big) // 44 (300 mod 256)
	fmt.Println(small)

	// number to string: string(65) is NOT "65", it is the character "A"
	fmt.Println(string(rune(65))) // "A"
}
