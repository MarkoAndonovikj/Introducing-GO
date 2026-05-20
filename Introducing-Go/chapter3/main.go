package main

// func main() {
// 	var x string = "Hello, World"
// 	fmt.Println(x)
// }

// func main() {
// 	var x string
// 	x = "first"
// 	fmt.Println(x)
// 	x = "second"
// 	fmt.Println(x)
// }

// func main() {
// 	var x string
// 	x = "first"
// 	fmt.Println(x)
// 	x = x + " second"
// 	fmt.Println(x)
// }

// func main() {
// 	var x string = "hello"
// 	var y string = "world"
// 	fmt.Println(x == y)
// }

// func main() {
// 	x := 1111
// 	fmt.Println(x)
// }

// func main() {
// 	dogsName := "Max"
// 	fmt.Println("My dogs name is", dogsName)
// }

// var x string = "Hello, World"
// func main() {
// 	fmt.Println(x)
// }

// func f() {
// 	fmt.Println(x)
// }

// func main() {
// 	const x string = "Hello, World"
// 	fmt.Println(x)
// }

// func main() {
// 	fmt.Print("Enter a number: ")
// 	var input float64
// 	fmt.Scanf("%f", &input)
// 	output := input * 2
// 	fmt.Println(output)
// }

// EXERCISES
// 1. What are two ways to create a new variable?
// 2. What is the value of x after running x := 5; x += 1?
// 3. What is scope? How do you determine the scope of a variable in Go?
// 4. What is the difference between var and const?
// 5. Using the example program as a starting point, write a program that converts
// from Fahrenheit into Celsius (C = (F − 32) * 5/9).
// 6. Write another program that converts from feet into meters (1 ft = 0.3048 m).

// 1
// var x string = "Hello"
// x := "World"

// 2
// func main() {
// 	x := 5
// 	x += 1
// 	fmt.Println(x)
// }
// x=6

// 3
// Scope is the region of the code confined in brackets ({}) where a variable is accessible.
// A variable declared inside a function is only accessible within that function.
// A variable declared outside any function is accessible throughout the package.

// 4
// The difference is that var can be changed througout the code while const remains constant and cant be changed once used.

// 5
// func main() {
// 	fmt.Print("enter temprature in farehneit:")
// 	var input float64
// 	fmt.Scanf("%f", &input)
// 	output := (input - 32) * 5 / 9
// 	fmt.Println("temprature in celsius is:", output)
// }

// 6
// func main() {
// 	fmt.Println("Enter length in feet")
// 	var input float64
// 	fmt.Scanf("%f", &input)
// 	output := input * 0.3048
// 	fmt.Println("Length in meters:", output)
// }
