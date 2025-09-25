package main

import (
	"fmt"
	"sync"
	"time"
)

var limiter = make(chan time.Time, 3)

var requests = make(chan int, 5)

var quit = make(chan bool)


func main() {

	var wg sync.WaitGroup

	ticker := time.NewTicker(200*time.Millisecond)

	for range 3 {
		limiter <- time.Now()
	}

	wg.Add(1)

	go func() {
		defer wg.Done()
		for {
			select {
			case t := <- ticker.C:
				limiter <- t
			case <-quit:  // You are mortal you need quit pattern. Just be sure only 1 Goroutine per quit channel
				close(limiter)
				return
			}
		}
	}()


	for i:=0 ; i<5; i++ {

		requests <- i
	}

	close(requests)



	for elem:= range(requests) {
		val := <-limiter
		fmt.Printf("Handle Req : %d %s\n", elem, val)
	}

	quit <- true

	wg.Wait()

}