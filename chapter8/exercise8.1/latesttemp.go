package main

import (
	"fmt"
	"math/rand"
	"time"
)

func generateTemp() chan int {
	output := make(chan int)

	go func() {
		temp := 50 // fahrenheit
		for {
			// This can be a blocking operation if no receiving channel
			// is ready to receive.
			output <- temp
			temp += rand.Intn(3) - 1
			time.Sleep(200 * time.Millisecond)
		}
	}()
	return output
}

func outputTemp(input chan int) {
	go func() {
		for {
			fmt.Println("Current temp:", <-input)
			time.Sleep(2 * time.Second)
		}
	}()
}

// REMEMBER!
// With unbuffered channels, a send operation cannot complete
// until a receiver is available and actually waiting.
func main() {
	tempSource := generateTemp()
	temperaturesContainer := make(chan int)
	outputTemp(temperaturesContainer)

	latest := <-tempSource

	for {
		select {
		case currentTemp := <-tempSource:
			fmt.Println("current t:", currentTemp)
			latest = currentTemp
		case temperaturesContainer <- latest:
		}
	}
}
