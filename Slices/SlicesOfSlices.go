package main

import "fmt"

func createMatrix1(rows, columns int) (matrix [][]int) {
	// we need every cell to be the result of i * j
	matrix = make([][]int, rows)
	for i := 0; i < rows; i++ {
		matrix[i] = make([]int, columns)
		for j := 0; j < columns; j++ {
			matrix[i][j] = i * j
		}
	}
	return
}

func createMatrix2(rows, columns int) (matrix [][]int) {
	// we need every cell to be the result of i * j
	matrix = make([][]int, 0) // 0 for now, we will append later
	for i := 0; i < rows; i++ {
		row := make([]int, 0) // 0 for now, we will append later
		for j := 0; j < columns; j++ {
			row = append(row, i*j)
		}
		matrix = append(matrix, row)
	}
	return
}

func main() {
	fruits := []string{"Apple", "Banana", "Grape"}

	// Ranges: easier way for iteration over slices
	/*
		for INDEX, ELEMENT := range SLICE {
			// LOOP BODY
		}
	*/

	for i, fruit := range fruits {
		fmt.Println(i, fruit)
	}

	matrix := createMatrix1(5, 5)
	for i := range matrix {
		for j := range matrix[i] {
			fmt.Printf("%d ", matrix[i][j])
		}
		fmt.Println()
	}

	fmt.Println()

	// we can even make it shorter, by iterating ove the matrix as an array of rows
	for _, row := range matrix {
		fmt.Println(row)
	}
}
