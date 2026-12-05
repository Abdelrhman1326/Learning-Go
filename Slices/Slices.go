package main

import (
	"fmt"
	"slices"
)

func main() {
	// As discussed in the arrays chapter, slices are views of underlying arrays.
	// They are dynamically allocated and can mutate the original array,
	// meaning Go slices serve the same role as C++ vectors and Java ArrayLists.

	// var s []int             // nil slice: no memory allocated yet (len = 0, cap = 0, s == nil)
	// s := []int{}            // empty slice literal: non-nil base, len = 0, cap = 0
	// s := []int{10, 20, 30}  // slice literal with initial values: len = 3, cap = 3
	// s := make([]int, 5)     // pre-allocated: len = 5, cap = 5, zero-initialized [0, 0, 0, 0, 0]
	// s := make([]int, 0, 5)  // pre-allocated capacity: len = 0, cap = 5

	// Slicing Expressions (slice[low:high])
	nums := []int{10, 20, 30, 40, 50}
	a := nums[1:4] // [20, 30, 40] -> len = 3, cap = 4 (shares memory from index 1 to end)
	b := nums[:3]  // [10, 20, 30] -> len = 3, cap = 5
	c := nums[2:]  // [30, 40, 50] -> len = 3, cap = 3
	d := nums[:]   // [10, 20, 30, 40, 50] -> len = 5, cap = 5

	fmt.Println(a, b, c, d)

	// to get the len of a slice we can use len(slice), for capacity use cap(slice)
	fmt.Println(len(a), len(b), len(c), len(d))
	fmt.Println(cap(a), cap(b), cap(c), cap(d))
	fmt.Println(cap([]int{10, 20, 30}))
	fmt.Println(cap(make([]int, 5)))

	// Variadic functions are useful when we want to pass a dynamic number of arguments
	fmt.Println(sum(1, 2, 3))
	fmt.Println(sum(1, 2, 3, 4, 5))

	// We can also use the unpacking operator (...) to pass the elements of a slice
	fmt.Println(sum(nums...))
	fmt.Println(sum(a...))

	// fmt.Println(sum(a...)) // a... is fine because a is a slice
	// fmt.Println(sum(nums...)) // nums... is fine because nums is a dynamic sized array "a slice underneath"
	// but if we want to pass a fixed size array to a variadic function we will need to slice it first arr[:]
	arr := [3]int{1, 2, 3}
	fmt.Println(sum(arr[:]...))

	// Appending to Slices: func append(slice []T, elems ...T) []T

	// Rule 1: Always assign append's return value back to the slice (s = append(s, ...)).
	// If len == cap, Go allocates a new, larger backing array and returns a new header;
	// if len < cap, Go writes in place to the existing backing array.
	list := []int{10, 20}
	list = append(list, 30) // appends 1 item of type T -> [10, 20, 30]

	// Rule 2: append is variadic, so you can pass multiple comma-separated items of type T.
	list = append(list, 40, 50) // appends multiple items of type T -> [10, 20, 30, 40, 50]

	// Rule 3: Use the spread operator (...) to unpack another slice ([]T) into individual items.
	// Note: Values are copied into the backing array (hard copy for primitives/structs, shallow copy for pointers).
	extra := []int{60, 70}
	list = append(list, extra...) // unpacks slice []T into items -> [10, 20, 30, 40, 50, 60, 70]
	fmt.Println("list:", list)

	// Rule 4: Sub-slice capacity trap - if a sub-slice has spare capacity (len < cap),
	// appending to it will overwrite the parent slice's remaining elements in shared memory!

	// this happens only if you make a slice on a slice like the following example; they would have a shared memory
	// and the child slice can't expand the capacity of the parent slice, to prevent overriding append directly to parent

	base := []int{1, 2, 3, 4}
	sub := base[1:3]       // [2, 3], len = 2, cap = 3 (shares memory with base)
	sub = append(sub, 999) // overwrites base[3] (4 -> 999) because cap had room!
	fmt.Println("base:", base, "sub:", sub)

	// Rule 5: Use 3-index slicing (low:high:max) to lock cap == len on a sub-slice.
	// This forces append() to allocate a brand-new array instead of mutating the parent.
	safeSub := base[1:3:3]         // [2, 3], len = 2, cap = 2
	safeSub = append(safeSub, 888) // guaranteed new allocation; base is untouched
	fmt.Println("base:", base, "safeSub:", safeSub)

	// Rule 6: Never rely on append's dynamic capacity behavior for isolation.
	// To guarantee a hard copy of a slice of values, use copy() or slices.Clone().
	hardCopy := slices.Clone(list) // or: dst := make([]int, len(list)); copy(dst, list)
	hardCopy[0] = -1               // does NOT affect list
	fmt.Println("list[0]:", list[0], "hardCopy[0]:", hardCopy[0])
}

// Variadic functions
func sum(nums ...int) float64 {
	// nums is just a slice
	total := 0.0 // or var total float64
	for i := 0; i < len(nums); i++ {
		total += float64(nums[i])
	}
	return total
}
