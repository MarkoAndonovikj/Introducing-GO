package main

import "fmt"

// The For Statemant:

func main() {
	i := 1
	for i <= 10 {
		fmt.Println(i)
		i = i + 1
	}
}

// func main() {
// 	for i := 1; i <= 10; i++ {
// 		fmt.Println(i)
// 	}
// }

// The if Statement:

// func main() {

// 	for i := 1; i <= 10; i++ {
// 		if i%2 == 0 {
// 			fmt.Println(i, "even")
// 		} else {
// 			fmt.Println(i, "odd")
// 		}

// 	}

// }

//The switch Statement:

// func main() {

// 	for i := 1; i <= 10; i++ {
// 		if i%2 == 0 {
// 			fmt.Println(i, "even")
// 		} else {
// 			fmt.Println(i, "odd")
// 		}
// 		switch i {
// 		case 0:
// 			fmt.Println("Zero")
// 		case 1:
// 			fmt.Println("One")
// 		case 2:
// 			fmt.Println("Two")
// 		case 3:
// 			fmt.Println("Three")
// 		case 4:
// 			fmt.Println("Four")
// 		case 5:
// 			fmt.Println("Five")
// 		default:
// 			fmt.Println("Unknown Number")
// 		}
// 	}

// }

// Exercises

// 1. What does the following program print?
// i := 10
// if i > 10 {
//  fmt.Println("Big")
// } else {
//  fmt.Println("Small")
// }
// 2. Write a program that prints out all the numbers between 1 and 100 that are
// evenly divisible by 3 (i.e., 3, 6, 9, etc.).
// 3. Write a program that prints the numbers from 1 to 100, but for multiples of
// three, print “Fizz” instead of the number, and for the multiples of five, print
// “Buzz.” For numbers that are multiples of both three and five, print “FizzBuzz.”

// 1.It will print small because the assigned value of i is 10
//and because 10 is not > than 10 it will jump to else and print "Small"

//2.
// func main() {
// 	for i := 1; i <= 100; i++ {
// 		if i%3 == 0 {
// 			fmt.Println(i)
// 		}
// 	}
// }

//3.
// func main() {
// 	for i := 1; i <= 100; i++ {
// 		if i%3 == 0 && i%5 == 0 {
// 			fmt.Println("FizzBuzz")
// 		} else if i%3 == 0 {
// 			fmt.Println("Fzz")
// 		} else if i%5 == 0 {
// 			fmt.Println("Buzz")
// 		} else {
// 			fmt.Println(i)
// 		}
// 	}
// }
