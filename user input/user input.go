package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	var name string
	var age int

	// Limitation: these read one word at a time, so "John Smith" would only give you "John".
	fmt.Print("Please enter your name and age: ")
	fmt.Scan(&name, &age)
	fmt.Printf("Hello %s, you are %d years old.\n", name, age)

	// If you want to read full lines, including spaces use a reader
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter your full name: ")
	fullname, err := reader.ReadString('\n')
	if err != nil {
		fmt.Println("error while reading input: ", err)
	} else {
		fullname = strings.TrimSpace(fullname) // trims the trailing newline
		fmt.Printf("Hello %s\n", fullname)
	}

	// bufio.Scanner (best for line-by-line or multiple lines)
	fmt.Println("Enter multiline text: ")
	scanner := bufio.NewScanner(os.Stdin)
	if scanner.Scan() {
		input := scanner.Text()
		fmt.Println("\nYou typed: ", input)
	}
}
