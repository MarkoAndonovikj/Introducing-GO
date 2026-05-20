//FUNCTIONS

package main

import "fmt"

//PARAMETER NAMES can be different:
// func average(xs []float64) float64 {
// 	// panic("Not Implemented")
// 	total := 0.0
// 	for _, v := range xs {
// 		total += v
// 	}
// 	return total / float64(len(xs))
// }
// func main() {
// 	budget := []float64{98, 93, 77, 82, 83}
// 	fmt.Println(average(budget))
// }

//VARIABLES must be passed to functions
//Functions don’t have access to anything in the calling function unless it’s passed
//in explicitly.
// func f() {
//  fmt.Println(x)
// }
// func main() {
//  x := 5
//  f()
// }

// func f(x int) {
//  fmt.Println(x)
// }
// func main() {
//  x := 5
//  f(x)
// }

//FUNCTIONS form call stacks
//When average is running
// | average |
// | main    |
//After average returns
// |main|

//RETURN TYPES can have names
//Without:
// func square(x int) int {
// 	return x * x
// }
//With named returns:
//func square(x int) (result int) {
// 	result = x * x
// 	return
// }
//Multiple named return values:
// func divide(a, b int) (quotient int, remainder int) {
// 	quotient = a / b
// 	remainder = a % b
// 	return
// }

// func f(a, b int) (int, int) {
// 	return a / b, a % b
// }
// func main() {
// 	q, r := f(10, 5)
// 	fmt.Println(q, r)
// }

//VARIADIC FUNCTIONS
// func add(args ...int) int {
// 	total := 0
// 	for _, v := range args {
// 		total += v
// 	}
// 	return total
// }
// func main() {
// 	fmt.Println(add(1, 2, 3, 3, 3, 3, 3))
// }

// func add(args []int) int {
// 	total := 0
// 	for _, v := range args {
// 		total += v
// 	}
// 	return total
// }
// func main() {
// 	args := []int{1, 2, 3, 2, 2, 2, 2}
// 	fmt.Println(add(args))
// }

// func add(args ...int) int {
// 	total := 0
// 	for _, v := range args {
// 		total += v
// 	}
// 	return total
// }
// func main() {
// 	args := []int{1, 2, 3, 2, 2, 2, 2}
// 	fmt.Println(add(args...))
// }

// func multiply(args ...int) (multiply int, remainder int) {
// 	multiply = 3 * 5
// 	remainder = 5 % 3
// 	return
// }

// func main() {
// 	fmt.Println(multiply(3, 5))
// }

//CLOSURE

// func main() {
// 	add := func(x, y int) int {
// 		return x + y
// 	}
// 	fmt.Println(add(1, 2))
// }

// func main() {
// 	x := 0
// 	increment := func() int {
// 		x++
// 		return x
// 	}
// 	fmt.Println(increment())
// 	fmt.Println(increment())
// 	fmt.Println(increment())
// }

// func makeEvenGenerator() func() uint {
// 	i := uint(0)
// 	return func() (ret uint) {
// 		ret = i
// 		i += 2
// 		return
// 	}
// }
// func main() {
// 	nextEven := makeEvenGenerator()
// 	fmt.Println(nextEven()) // 0
// 	fmt.Println(nextEven()) // 2
// 	fmt.Println(nextEven()) // 4
// }

//RECURSION

// func factorial(x uint) uint {
// 	if x == 0 {
// 		return 1
// 	}
// 	return x * factorial(x-1)
// }

// func main() {
// 	fmt.Println(factorial(5))
// }

//defer, panic, and recover

// func first() {
// 	fmt.Println("1st")
// }

// func second() {
// 	fmt.Println("2nd")
// }

// func main() {
// 	defer second()
// 	first()
// }

// func main() {
// 	defer func() {
// 		str := recover()
// 		fmt.Println(str)
// 	}()
// 	panic("PANIC")
// }

//Pointers, * and & operators, and new

// func zero(xPtr *int) {
// 	*xPtr = 0
// }

// func main() {
// 	x := 5
// 	zero(&x)
// 	fmt.Println(x)

// }

// func one(xPtr *int) {
// 	*xPtr = 1
// }

// func main() {
// 	xPtr := new(int)
// 	one(xPtr)
// 	fmt.Println(*xPtr)
// }

//EXERCISES
// 1. sum is a function that takes a slice of numbers and adds them together. What
// would its function signature look like in Go?
// 2. Write a function that takes an integer and halves it and returns true if it was even
// or false if it was odd. For example, half(1) should return (0, false) and
// half(2) should return (1, true).
// 3. Write a function with one variadic parameter that finds the greatest number in a
// list of numbers.
// 4. Using makeEvenGenerator as an example, write a makeOddGenerator function
// that generates odd numbers.
// 5. The Fibonacci sequence is defined as: fib(0) = 0, fib(1) = 1, fib(n) =
// fib(n-1) + fib(n-2). Write a recursive function that can find fib(n).
// 6. What are defer, panic, and recover? How do you recover from a runtime panic?
// 7. How do you get the memory address of a variable?
// 8. How do you assign a value to a pointer?
// 9. How do you create a new pointer?
// 10. What is the value of x after running this program:
// func square(x *float64) {
//  *x = *x * *x
// }
// func main() {
//  x := 1.5
//  square(&x)
// }
// 11. Write a program that can swap two integers (x := 1; y := 2; swap(&x, &y)
// should give you x=2 and y=1).

//1.
// func sum(x []int) int {
// 	total := 0
// 	for _, v := range x {
// 		total += v
// 	}
// 	return total
// }
// func main() {
// 	x := []int{1, 2, 3, 4}

// 	fmt.Println(sum(x))
// }

//2.

// func half(x int) (int, bool) {
// 	return x / 2, x%2 == 0
// }

// func main() {
// 	x := []int{4, 5, 6}
// 	for _, v := range x {
// 		halve, even := half(v)
// 		fmt.Println(halve, even)
// 	}

// }

//3.
// func greatest(x ...int) int {
// 	var greatest int
// 	for i, v := range x {
// 		if i == 0 || v > greatest {
// 			greatest = v
// 		}
// 	}
// 	return greatest
// }

// func main() {
// 	fmt.Println(greatest(1, 2, 3, 4, 5, 6))
// }

//4.
// func makeOddGenerator() func() (ret uint) {
// 	i := uint(1)
// 	return func() (ret uint) {
// 		ret = i
// 		i += 3
// 		return
// 	}
// }

// func main() {
// 	makeOdd := makeOddGenerator()
// 	fmt.Println(makeOdd())
// 	fmt.Println(makeOdd())
// 	fmt.Println(makeOdd())
// }

//5.
// func fibonacci(n int) int {
// 	if n == 0 {
// 		return 0
// 	} else if n == 1 {
// 		return 1
// 	}
// 	return fibonacci(n-1) + fibonacci(n-2)
// }

// func fibonacci(n int) int {
// 	switch n {
// 	case 0:
// 		return 0
// 	case 1:
// 		return 1
// 	default:
// 		return fibonacci(n-1) + fibonacci(n-2)
// 	}
// }

// func main() {
// 	n := 4
// 	fmt.Println(fibonacci(n))
// }

//6.defer is used to schedule a function call to run later
//or after another function, right before the surrounding function returns.
//We use panic to kill a piece of code that we are sure of will break
//or crash our program. Then we use recover inside a deffered function
//so that we set our code to run from a safe point and ensure the program runs.

//7.We get the memory address of a variable by using the & operator

//8.To assign a value to a pointer we derefrence the pointer using * operator
//followed by the type of the stored value

//9.By using the & operator or by using the built in new function.New takes
//a type as an argument allocates memory and returns a pointer to it.

//10.	2.25
// func square(x, y *float64) *float64 {
// 	*x = *x * *x
// }
// func main() {
// 	x := 1.5
// 	square(&x)
// 	fmt.Println((x))
// }

//11.
func swap(x, y *int) *int {
	*x = 2
	*y = 1
	return x
}

func main() {
	x := 1
	y := 2
	swap(&x, &y)
	fmt.Println((x), (y))
}
