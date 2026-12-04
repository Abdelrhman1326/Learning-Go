package main

import "fmt"

func main() {
	// in go we determine the array size first then it's type
	// so if a function returns an array it's signature will look like this:
	// func getMessages() [10]string {}

	primes := [6]int{2, 3, 5, 7, 11, 13}
	fmt.Print("Primes: ")
	for i := 0; i < 6; i++ {
		fmt.Printf("%d ", primes[i])
	}
	fmt.Println()

	primes_from_function := getPrimes()
	fmt.Print("Primes: ")
	for i := 0; i < 6; i++ {
		fmt.Printf("%d ", primes_from_function[i])
	}
	fmt.Println()
}

func getPrimes() (primes [6]int) {
	primes = [6]int{2, 3, 5, 7, 11, 13}
	return
}
