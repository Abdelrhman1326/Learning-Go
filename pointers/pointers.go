package main

import (
	"fmt"
	"strings"
)

func main() {
	var p *string        // string pointer
	name := "AbdElrhman" // normal string variable
	p = &name            // & (address-of operator) extracts the address of the variable and then we assign it as a pointer value
	// pointers are variables that carry memory addresses as values
	// and dereferencing them using the * (dereferencing operator) give us access to the value that the pointer points to
	fmt.Println(p)     // the memory address to which the pointer is pointing
	fmt.Println(&p)    // the memory address in which the pointer is stored
	fmt.Println(*p)    // the value stored at the address to which the pointer is pointing // AbdElrhman
	fmt.Println(&name) // the memory address in which name is stored, same result as fmt.Println(p)

	// because name variable value is stored at the same place that the pointer points to
	// then changing the value using the pointer dereferencing also changes the value of name

	*p = "Not AbdElrhman"
	fmt.Println(name) // Not AbdElrhman

	// passing by pointers
	message := "username: AbdElrhman, password: passw0rd"
	fmt.Println(message)   // username: AbdElrhman, password: passw0rd
	hidePassowrd(&message) // pass the memory address and receive it in a pointer of the same type
	fmt.Println(message)   // username: AbdElrhman, password: ********

	// methods with pointer receivers (functions attached to a type that receive a pointer to it)
	person := Person{name: "AbdElrhman", age: 20}
	fmt.Printf("Before calling the pointer receiver: %+v\n", person)
	person.changeName("Not AbdElrhman")
	fmt.Printf("Before calling the pointer receiver: %+v\n", person)
}

// pointers can be used for passing by pointers too, when you need a function that mutates the original passed value not a copy of it
func hidePassowrd(message *string) { // the parameter is a pointer to string (the caller has to pass the memory address of his variable)
	if message == nil {
		return
	}
	*message = strings.ReplaceAll(*message, "passw0rd", "********")
}

// methods (functions attached to a type) very frequently use pointer receivers rather than value receivers,
// often because they need to mutate the receiver

type Person struct {
	name string
	age  int
}

func (p *Person) changeName(name string) {
	p.name = name // same as (*p).name, since Go automatically dereferences struct pointers
}

// func (p *Person) changeName(name string)
//       └───┬───┘  └───┬────┘ └────┬────┘
//        receiver    method    parameter
//                     name
