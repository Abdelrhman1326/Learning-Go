package main

import "fmt"

func main() {
	// %v the default representation
	// %f interpolate a decimal
	// %.2f interpolate a decimal; limit decimal points to 2 decimal points
	// %d interpolate an integer in decimal form
	// %s interpolate a string

	n := 10.5555
	name := "AbdElrhman"

	fmt.Printf("%v\n", n)
	fmt.Printf("%d\n", int(n))
	fmt.Printf("%f\n", n)
	fmt.Printf("%.1f\n", n)
	fmt.Printf("%.2f\n", n)
	fmt.Printf("%s\n", name)

	fmt.Println()

	// %b base two binary
	// %x hexadecimal lowercase
	// %X hexadecimal uppercase
	// %#x hexadecimal lowercase with 0x prefix
	// %#X hexadecimal uppercase with 0X prefix
	// %c unicode character for a code point

	m := 65

	fmt.Printf("%b\n", m)
	fmt.Printf("%x\n", m)
	fmt.Printf("%X\n", m)
	fmt.Printf("%#x\n", m)
	fmt.Printf("%#X\n", m)
	fmt.Printf("%c\n", m)
}
