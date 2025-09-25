package main

import (
	"fmt"
	"time"
	"sync"
)

var limiter = make(chan int, 5)

func main() {

	var wg sync.WaitGroup

	wg.Add(1)
	go func() {
		defer wg.Done()

		for i:=0; i < 5; i++ {

			limiter <- i
		}
		close(limiter)
	}()

	wg.Add(1)
	go func() {

		defer wg.Done()
		for val := range limiter {
			time.Sleep(200*time.Millisecond)
			// val := <- limiter
			fmt.Printf("Handle %d \n", val)
		}
	}()

	wg.Wait()
}