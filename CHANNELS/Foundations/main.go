package main

import "fmt"

func main() {
	// Channels are used to transfer data between 2 differente go routines
	// It works kinda like a portal a channel can't store data it just passes it
	// You can get in a deadlock if not used correctly

	/* ============= First Example (Unbuffured Channel) ===================

	In this first example is a channel that will currently run into a deadlock
	due to the fact it's not simultaneaous. DeadLock example.

	The only way for them to run simultaneaously is using go routines	*/
	// In case you wan't to see the deadlock just comment out, go func()

	dataChan := make(chan int)

	go func() {
		dataChan <- 789 // Adds data to the channel
	}()

	n := <-dataChan // Consumes/Receives the data

	fmt.Printf("n = %d\n", n)

	/* ============= Second Example (Buffured Channel)===================
	In this second example we don't need to create a go func since the channel
	has a size of 1, in case you want to see a deadlock uncomment line 35
	*/

	dataChan2 := make(chan int, 1)
	dataChan2 <- 781 // Adds data to the buffered channel
	//dataChan2 <- 72  // Adds a second data to the buffered channel - causing deadlock

	n = <-dataChan2 // Consumes/Receives the data

	fmt.Printf("n = %d\n", n)

}
