package main

import (
	"fmt"
	"math"
	"math/rand/v2"
)

func primesOnly(inputs <-chan int) <-chan int {
	results := make(chan int)
	go func() {
		for c := range inputs {
			isPrime := c != 1
			for i := 2; i <= int(math.Sqrt(float64(c))); i++ {
				if c%i == 0 {
					isPrime = false
					break
				}
			}

			if isPrime {
				fmt.Println("there is a prime", c)
				results <- c
			}
		}
	}()

	return results
}

func main() {
	numbersChannel := make(chan int)
	primes := primesOnly(numbersChannel)
	// primesOnly(numbersChannel)

	// Select statement can be used to send and receive from a channel.
	for i := 0; i < 10; {
		fmt.Println("there is a prime2")
		select {
		case numbersChannel <- rand.IntN(100000000) + 1:
			fmt.Println("sending to numbersChannel")
		case p := <-primes:
			fmt.Println("Found prime:", p)
			i++
		}
	}
}

// package main

// import (
// 	"fmt"
// 	"math"
// 	"math/rand"
// )

// func primesOnly(inputs <-chan int) <-chan int {
// 	results := make(chan int)
// 	go func() {
// 		for c := range inputs {
// 			isPrime := c != 1
// 			for i := 2; i <= int(math.Sqrt(float64(c))); i++ {
// 				if c%i == 0 {
// 					isPrime = false
// 					break
// 				}
// 			}

// 			if isPrime {
// 				results <- c
// 			}
// 		}
// 	}()
// 	return results
// }

// func main() {
// 	numbersChannel := make(chan int)
// 	primes := primesOnly(numbersChannel)

// 	for i := 0; i < 10; {
// 		select {
// 		case numbersChannel <- rand.Intn(1000000000) + 1:
// 		case p := <-primes:
// 			fmt.Println("Found prime:", p)
// 			i++
// 		}
// 	}
// }
