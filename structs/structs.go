package main

import "fmt"

type Car struct {
	Make  string
	Model string
	Year  uint16 // max = 65535
}

// attached function: c.Describe()
func (c Car) Describe() string {
	return fmt.Sprintf("%d %s %s", c.Year, c.Make, c.Model)
}

// non-attached function: Describe(c)
func Describe(c Car) string {
	return fmt.Sprintf("%d %s %s", c.Year, c.Make, c.Model)
}

// structs can be nested even if the nested one is the same parent type (as long as nested as a pointer)
type Node struct {
	value int
	next  *Node // pointer to another node
	prev  *Node // pointer to another node
}

// embedded structs: composition with promotion (NOT inheritance)
// ElectricCar "has a" Car, but Car's fields and methods are promoted to it
type ElectricCar struct {
	Car                // embedded: no field name, just the type
	BatteryKWh float64 // extra field
}

// shadows the promoted Car.Describe (this is not overriding)
func (e ElectricCar) Describe() string {
	return fmt.Sprintf("%s (%.0f kWh)", e.Car.Describe(), e.BatteryKWh)
}

func main() {
	c1 := Car{Make: "Toyota", Model: "Corolla", Year: 2020}
	// we can also use the longer way: var c Car = Car{Make: "Toyota", Model: "Corolla", Year: 2020}
	// positional fields: var c Car = Car{"Toyota", "Corolla", 2020}

	fmt.Println(c1)            // {Toyota Corolla 2020}
	fmt.Printf("%v\n", c1)     // {Toyota Corolla 2020}
	fmt.Printf("%+v\n", c1)    // {Make:Toyota Model:Corolla Year:2020}
	fmt.Printf("%#v\n", c1)    // main.Car{Make:"Toyota", Model:"Corolla", Year:2020}
	fmt.Println(c1.Describe()) // 2020 Toyota Corolla

	c1.Year = 2021
	fmt.Println(c1.Year) // 2021

	fmt.Println(Describe(c1))
	println()

	// anonymous structs:
	// anonymous structs (use them when you have no reason to instantiate more than one struct instance)
	anotherCar := struct {
		Make  string
		Model string
	}{
		Make:  "tesla",
		Model: "model 3",
	}

	fmt.Println(anotherCar)

	/*
	   closest c equivalent:

	   struct {
	       const char *make;
	       const char *model;
	   } myCar = { .make = "tesla", .model = "model 3" };
	*/

	// embedded structs:
	// note: when creating an embedded struct literal, you must name the embedded type as the field
	e1 := ElectricCar{
		Car:        Car{Make: "Tesla", Model: "Model 3", Year: 2023},
		BatteryKWh: 75,
	}

	fmt.Println(e1.Make)           // Tesla       (promoted field, same as e1.Car.Make)
	fmt.Println(e1.Car.Make)       // Tesla       (the real path)
	fmt.Println(e1.Describe())     // 2023 Tesla Model 3 (75 kWh)   (ElectricCar's own method wins)
	fmt.Println(e1.Car.Describe()) // 2023 Tesla Model 3            (the embedded one is still reachable)
	fmt.Printf("%+v\n", e1)        // {Car:{Make:Tesla Model:Model 3 Year:2023} BatteryKWh:75}

	// no "is-a": an ElectricCar is NOT a Car
	// fmt.Println(Describe(e1))   // compile error: cannot use e1 as Car
	fmt.Println(Describe(e1.Car)) // pass the inner part instead

	/*
	   closest c equivalent (struct as first member, access through .car):

	   typedef struct {
	       Car car;
	       double battery_kwh;
	   } ElectricCar;

	   e1.car.make   // Go: e1.Make (auto-promoted)
	*/
}
