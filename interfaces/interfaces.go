package main

import (
	"fmt"
	"math"
	"reflect"
)

// Interfaces in Go are collections of method signatures.
//
// Unlike Java, there is no "implements" keyword (nominal typing).
// Go uses structural typing: if a type has all the methods the interface
// declares, with matching signatures, the compiler automatically treats
// that type as satisfying the interface. The compiler is checking the
// shape of the type, not its declared name.
//
// So instead of "I declare that I implement this interface", it's
// "if you implement all my methods, I will consider you my type".
type shape interface {
	area() float64
	perimeter() float64
}

type rect struct {
	width, height float64
}

// rect never says it implements shape. Having both area() and perimeter()
// is enough for it to count as a shape.
func (r rect) area() float64 {
	return r.width * r.height
}
func (r rect) perimeter() float64 {
	return (r.width + r.height) * 2
}

type circle struct {
	radius float64
}

// circle is also a shape implicitly, with no relationship to rect.
func (c circle) area() float64 {
	return math.Pi * math.Pow(c.radius, 2)
}
func (c circle) perimeter() float64 {
	return 2.0 * math.Pi * c.radius
}

// Describe works for every shape. The parameter type is the interface,
// so it accepts any value whose type has area() and perimeter().
// No casting happens: the interface value remembers the concrete type
// (rect or circle) it was given, and method calls like s.area() are
// dispatched to that type's method at runtime.
// reflect.TypeOf(s).Name() also returns the concrete type name,
// not "shape", for the same reason.
func Describe(s shape) {
	fmt.Printf(
		"This shape is a: %s\nArea = %.2f\nPerimeter = %.2f\n",
		reflect.TypeOf(s).Name(),
		s.area(),
		s.perimeter(),
	)
}

// it would be better to name the function parameters in the interfaces
// the functionality is identical, but it would read much better
type Copyable interface {
	clone() (copy Copyable)
}

// implement the interface for circle
func (c circle) clone() (c_clone circle) {
	c_clone = circle{radius: c.radius}
	return // naked return will work here due to return var naming
}

// Optional: Java-style compile-time check. If rect or circle ever stops
// satisfying shape, the error shows up here instead of at the place
// where they're used as a shape.
var _ shape = rect{}
var _ shape = circle{}

func main() {
	r := rect{width: 3, height: 4}
	c := circle{radius: 5}

	Describe(r)
	println()
	Describe(c)

	println()
	// circle is not only a shape, it's Copyable too, we can call clone on a circle object
	c_clone := c.clone()
	c_clone.radius *= 2
	Describe(c_clone)
	println()

	// type assertion; we can cast interface instances to their types with assertion
	var s shape = circle{radius: 1}
	c_shape, ok := s.(circle)

	if ok == true {
		Describe(c_shape)
		c_shape.radius *= 2
		Describe(c_shape)
	}

	println()

	/*
		we can also do an initial statement condition
		if c_shape, ok := s.(circle); ok {
			Describe(c_shape)
			c_shape.radius *= 2
			Describe(c_shape)
		} else {
			Println("The casted shape was not a circle!")
		}
	*/

	// Note: mutating c_shape doesn't mutate the original s shape, as c_shape is only a copy
	// to mutate the original instance:
	c_instance := circle{radius: 5}
	var s_pointer shape = &c_instance // pointer to circe

	// check wither s_pointer is pointer to a circle while casting it (assertion)
	if c_pointer, ok := s_pointer.(*circle); ok {
		// now we can modify the original value through the pointer
		(*c_pointer).radius *= 2
		// we can also do it without dereferencing, Go auto-dereferences struct pointers
		c_pointer.radius *= 2
	}

	// if we want to make multiple assertions; the better way may be to do a switch assertion
	switch v := s.(type) {
	case circle:
		fmt.Printf("A circle of radius = %v\n", v.radius)
	case rect:
		fmt.Printf("A rectangle of width = %v and height = %v\n", v.width, v.height)
	default:
		fmt.Println("Not a known shape")
	}


}
