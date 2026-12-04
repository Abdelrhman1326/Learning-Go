package main

import (
	"errors"
	"fmt"
)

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

	// Slices
	// slices are dynamically sized views that can show a slice of an array
	// the first number is inclusive while the second is exclusive
	fmt.Print("Primes sub-array: ")
	primes_window := primes[0:3] // the included indices are 0 1 2
	for i := 0; i < len(primes_window); i++ {
		fmt.Printf("%d ", primes_window[i])
	}
	fmt.Println()
}

const (
	PlanPro  = "pro"
	PlanFree = "free"
)

func getAllowedPrimes(plan string) (primesWindow []int, message string, err error) {
	allPrimes := getPrimes()
	if plan == PlanPro {
		primesWindow = allPrimes[:]
		message = "we returned all available primes"
		err = nil
		return
	}

	if plan == PlanFree {
		primesWindow = allPrimes[0:2]
		message = "pay to get access to more primes"
		err = nil
		return
	}

	primesWindow = nil
	message = ""
	err = errors.New("unsupported plan")
	return
}

func getPrimes() (primes [6]int) {
	primes = [6]int{2, 3, 5, 7, 11, 13}
	return
}
