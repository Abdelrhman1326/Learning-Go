package main

import "fmt"

func main() {
	ages := make(map[string]int)
	ages["AbdElrhman"] = 20
	ages["Yousuf"] = 20
	ages["Mohammed"] = 20

	majors := map[string]string{
		"AbdElrhman": "Computer Science",
		"Yousuf":     "Computer Science",
		"Mohammed":   "Computer Science",
	}

	fmt.Println(len(ages), len(majors))
	fmt.Println("Age of AbdElrhman is", ages["AbdElrhman"])
	fmt.Println("Major of AbdElrhman is", majors["AbdElrhman"])

	// deleting elements:
	delete(majors, "AbdElrhman")
	fmt.Println("Major of AbdElrhman is", majors["AbdElrhman"])

	// checking wither an element exist:
	major, ok := majors["AbdElrhman"]
	switch ok {
	case true:
		fmt.Println("AbdElrhman's major is", major)
	default:
		fmt.Println("AbdElrhman doesn't exist")
	}

	// shorter way using expression in if statement
	if major, ok := majors["AbdElrhman"]; ok {
		fmt.Println("major is", major)
	} else {
		fmt.Println("doesn't exist")
	}

	// nil maps
	// var m map[string]int gives a nil map. Reading from it is fine, but writing panics:
	var m map[string]int
	fmt.Println(m["a"]) // 0 // does not panic since reading is a safe operation that returns 0 in nil cases
	m["a"] = 1          // panic: assignment to entry in nil map
}
