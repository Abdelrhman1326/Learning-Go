package main

import (
	"errors"
	"fmt"
	"strconv"
)

func toNumber(text string) (num int, err error) {
	num, e := strconv.Atoi(text)
	if e != nil {
		err = errors.New("not a valid number")
		return
	}
	return
}

/*
	// other way:
	func toNumber(text string) (int, error) {
		num, err := strconv.Atoi(text)
		if err != nil {
			return num, errors.New("not a valid number")
		}
		return num, nil
	}
*/

func main() {
	num, err := toNumber("42")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Got:", num)
	}

	num, err = toNumber("42b")
	if err != nil {
		fmt.Println("Error:", err)
	} else {
		fmt.Println("Got:", num)
		fmt.Println()
	}

	// the new error: we can make an error object with a custom message using the errors package
	custom_error := errors.New("This is a custom error")
	fmt.Println(custom_error) // prints: This is a custom error

	// explanation for the following code is under the main
	username, e := findUser()
	if e != nil {
		fmt.Println("Error:", e)
	} else {
		fmt.Println("Got user:", username)
	}

	// we can also try to get the username from the error since it is an object of UserError
	if e != nil {
		if user_error, ok := e.(UserError); ok == true {
			fmt.Println("Error with the account of:", user_error.name)
		}
	}
}

// The error interface:
// error is a built-in interface with a single method:
//
//     type error interface {
//         Error() string
//     }
//
// Any type that has a method named Error() with this exact signature
// automatically satisfies error (implicit, no "implements" keyword),
// so it can be used wherever the type "error" is expected.

type UserError struct {
	name string // holds the username
}

func (e UserError) Error() string {
	return fmt.Sprintf("%v has a problem with their account!", e.name)
}

// Now a UserError can be treated as an error value, while still carrying
// extra, more specific data (e.g. name).

// Important note:
// To attach a function to a type in Go, declare it with a receiver. For a type to
// implement an interface, its method set must contain every method the interface
// requires, which means those methods must be defined with receivers. A plain
// function with a matching name and signature does not count.

func findUser() (string, error) {
	var account_is_active bool = false
	var username string = "AbdElrhman"
	if account_is_active == false {
		return "", UserError{username}
	}
	return "", nil
}
