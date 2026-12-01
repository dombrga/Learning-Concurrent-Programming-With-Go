package main

import (
	"fmt"
	"math/rand/v2"
	"time"
)

func generateAmounts(n int) <-chan int {
	amounts := make(chan int)
	go func() {
		defer close(amounts)
		for i := 0; i < n; i++ {
			// The first send to "amounts" channel is blocked until
			// select statement in the main function is reached.
			amounts <- rand.IntN(100) + 1
			time.Sleep(100 * time.Millisecond)
		}
	}()

	return amounts
}

func main() {
	sales := generateAmounts(50)
	expenses := generateAmounts(40)
	endOfDayAmount := 0

	for sales != nil || expenses != nil {
		select {
		case sale, moreData := <-sales:
			if moreData {
				fmt.Println("Sale of:", sale)
				endOfDayAmount += sale
			} else {
				sales = nil
			}
		case expense, moreData := <-expenses:
			if moreData {
				fmt.Println("Expense of:", expense)
				endOfDayAmount -= expense
			} else {
				expenses = nil
			}
		}
	}

	fmt.Println("End of day profit and loss:", endOfDayAmount)
}

/**
package main

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// fanIn merges multiple input channels into a single output channel.
func fanIn[T any](ctx context.Context, channels ...<-chan T) <-chan T {
	out := make(chan T)
	var wg sync.WaitGroup

	// Start a goroutine for each input channel
	for _, ch := range channels {
		wg.Add(1)
		go func(c <-chan T) {
			defer wg.Done()
			for {
				select {
				case <-ctx.Done():
					return
				case val, ok := <-c:
					if !ok {
						return
					}
					select {
					case <-ctx.Done():
						return
					case out <- val:
					}
				}
			}
		}(ch)
	}

	// Close the output channel once all input goroutines finish
	go func() {
		wg.Wait()
		close(out)
	}()

	return out
}

// generator simulates a worker producing values on its own channel
func generator(ctx context.Context, prefix string, delay time.Duration) <-chan string {
	ch := make(chan string)
	go func() {
		defer close(ch)
		for i := 1; i <= 3; i++ {
			select {
			case <-ctx.Done():
				return
			case <-time.After(delay):
				ch <- fmt.Sprintf("%s-%d", prefix, i)
			}
		}
	}()
	return ch
}

func main() {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Create independent input streams
	worker1 := generator(ctx, "WorkerA", 100*time.Millisecond)
	worker2 := generator(ctx, "WorkerB", 150*time.Millisecond)
	worker3 := generator(ctx, "WorkerC", 50*time.Millisecond)

	// Merge all streams into one
	merged := fanIn(ctx, worker1, worker2, worker3)

	for msg := range merged {
		fmt.Println("Received:", msg)
	}
}

**/
