package main

import "fmt"

func printNumbers(numbers <-chan int, quit chan int) {
	go func() {
		for i := 0; i < 10; i++ {
			fmt.Println(<-numbers)
		}
		close(quit)
	}()
}

func main() {

}
