package main

//Concurrency

//Goroutines

// func f(n int) {
// 	for i := 0; i < 10; i++ {
// 		fmt.Println(n, ":", i)
// 	}
// }

// func main() {
// 	go f(0)
// 	// for i := 0; i < 10; i++ {
// 	// 	go f(i)
// 	// }
// 	var input string
// 	fmt.Scanln(&input)
// }

// func f(n int) {
// 	for i := 0; i < 10; i++ {
// 		fmt.Println(n, ":", i)
// 		amt := time.Duration(rand.Intn(250))
// 		time.Sleep(time.Millisecond * amt)
// 	}
// }

// func main() {
// 	for i := 0; i < 10; i++ {
// 		go f(i)
// 	}
// 	var input string
// 	fmt.Scanln(&input)
// }

//Channels

// func pinger(c chan string) {
// 	for i := 0; ; i++ {
// 		c <- "ping"
// 	}
// }

// func ponger(c chan string) {
// 	for i := 0; ; i++ {
// 		c <- "pong"
// 	}
// }

// func printer(c chan string) {
// 	for {
// 		msg := <-c
// 		fmt.Println(msg)
// 		time.Sleep(time.Second * 1)
// 	}
// }

// func main() {
// 	var c chan string = make(chan string)
// 	go pinger(c)
// 	go ponger(c)
// 	go printer(c)

// 	var input string
// 	fmt.Scanln(&input)
// }

//Channel Direction

// func pinger(c chan<- string) {
// 	for i := 0; ; i++ {
// 		c <- "ping"
// 	}
// }

// func printer(c <-chan string) {
// 	for {
// 		msg := <-c
// 		fmt.Println(msg)
// 		time.Sleep(time.Second * 1)
// 	}
// }

// func main() {
// 	var c chan string = make(chan string)
// 	go pinger(c)
// 	go printer(c)

// 	var input string
// 	fmt.Scanln(&input)
// }

//Select

// func main() {
// 	c1 := make(chan string, 4)
// 	c2 := make(chan string)

// 	go func() {
// 		for {
// 			c1 <- "from 1"
// 			time.Sleep(time.Second * 2)
// 		}
// 	}()

// 	go func() {
// 		for {
// 			c2 <- "from 2"
// 			time.Sleep(time.Second * 3)
// 		}
// 	}()

// 	go func() {
// 		for {
// 			select {
// 			case msg1 := <-c1:
// 				fmt.Println("Message 1", msg1)
// 			case msg2 := <-c2:
// 				fmt.Println("Message 2", msg2)
// 			case <-time.After(time.Second * 2):
// 				fmt.Println("timeout")
// 			}
// 		}
// 	}()
// 	var input string
// 	fmt.Scanln(&input)
// }

//Buffered Channels

// func main() {
// 	c := make(chan int, 1)
// }

//Exercises

//1. How do you specify the direction of a channel type?
//2. Write your own Sleep function using time.After.
//3. What is a buffered channel? How would you create one
//   with a capacity of 20?

//1. By writing <- before or after chan in the function parameters

// func sendOnly(c chan<- string) {
// 	c<- "hello"
// }

// func receiveOnly( c <-chan string) {
// 	msg := <-c
// 	fmt.Println(msg)
// }

//2.

// func Sleep(d time.Duration) {
// 	<-time.After(d)
// }

//3.

// c := make(cha string, 20)
