package main

import (
	"errors"
	"fmt"
	"strconv"
)

func toNumber(text string) (int, error) {
	num, err := strconv.Atoi(text)
	if err != nil {
		return 0, errors.New("not a valid number")
	}
	return num, nil
}

func main() {
	num, err := toNumber("42")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Got:", num)

	num, err = toNumber("42b")
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	fmt.Println("Got:", num)
}
