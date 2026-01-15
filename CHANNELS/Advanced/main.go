package main

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

func main() {

	dataChan := make(chan int)

	// This is running on the background thread
	// go func() {
	// 	for i := 0; i < 1000; i++ {
	// 		dataChan <- i // Adds data to the channel
	// 	}
	// 	// Once the data being sent is finished remember to close
	// 	// so it doesn't keep 'listening' and runs into a deadlock
	// 	close(dataChan)
	// }()

	// // Runs on the main thread
	// for n := range dataChan {
	// 	fmt.Println(n)
	// }

	/* ============== More realistic example ==============*/

	go func() {
		// We need to track when the go routines are done so we can wait for them to complete
		wg := sync.WaitGroup{}

		/* sync.WaitGroup{} >> Definition: a synchronization primitive used to wait for a collection of goroutines
		to finish their execution before the main program proceeds*/
		for i := 0; i < 1000; i++ {
			wg.Add(1) // Adds one to the wait group
			// for each iteration of the loop it creates a new go routine
			go func() {
				defer wg.Done() // defer: just before returning calls wg.Done()
				result := DoWork()
				dataChan <- result
			}()
		}
		wg.Wait() // Waits intill it's all done
		close(dataChan)
	}()

	for n := range dataChan {
		fmt.Println(n)
	}

}

func DoWork() int {
	time.Sleep(time.Second)
	return rand.Intn(100)
}
