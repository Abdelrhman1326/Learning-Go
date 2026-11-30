package main

import "fmt"

func main() {
	// bool
	// int int8 int16 int32 int64
	// uint uint8 uint16 uint32 uint64 uintptr
	// byte (alias for uint8)
	// rune (alias for int32)
	// float32 float64
	// complex64 complex128
	// string

	// variable declaration

	var name string = "AbdElrhman"
	var age int = 20
	var pi float32 = 3.14159
	var status string
	status = "Alhamdulillah"
	fmt.Println(name, age, pi, status)

	var smsSendingLimit int // defaults to 0
	var costPerSms float64  // defaults to 0.0
	var hasPermission bool  // defaults to false
	var username string     // defaults to ""
	fmt.Printf("%d %.2f %t %s \n", smsSendingLimit, costPerSms, hasPermission, username)

	// short variable declaration

	empty := ""        // inferred to be string
	numCars := 10      // inferred to be integer
	temperature := 0.0 // inferred to be float
	isFunny := true    // inferred to be bool

	fmt.Printf("The type of empty is %T\n", empty)
	fmt.Printf("The type of numCars is %T\n", numCars)
	fmt.Printf("The type of temperature is %T\n", temperature)
	fmt.Printf("The type of isFunny is %T\n", isFunny)
}
