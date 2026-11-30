package main

import "fmt"

func main() {
	messageLen := 10
	maxMessageLen := 20

	if messageLen > maxMessageLen {
		fmt.Println("Message not sent!")
	} else if messageLen == maxMessageLen {
		fmt.Println("Message with max allowed length sent!")
	} else {
		fmt.Println("Message sent!")
	}

	// initial statements
	/*
		if INITIAL_STATEMENT ; CONDITION {
		}
	*/

	email := "example@example.com"
	if emailLength := len(email); emailLength > 20 {
		println("This email is too long!")
	} else {
		println("Email length is good!")
	}
}
