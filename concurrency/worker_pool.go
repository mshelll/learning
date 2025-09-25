package main

import (
	"fmt"
	"time"
	"sync"
)


var jobs = make(chan int, 5)
var results = make(chan int, 5)

var quit = make(chan bool)

var wg sync.WaitGroup


func handle(worker int) {

	defer wg.Done()

	for job := range(jobs) {

		time.Sleep(time.Second)
		fmt.Printf("Worker ID : %d Job ID : %d \n", worker, job)

		results <- worker+job
	}

	// <- quit   Quit pattern fails here why ?
}


func main() {

	for i := 0; i < 3; i++ {

		wg.Add(1)
		go handle(i)
	}

	for i := 0; i < 5; i++  {

		jobs <- i
	}

	close(jobs)

	// quit <- true

	for i:=0; i<5; i++ {

		fmt.Printf("res : %d \n", <-results)
	}

	wg.Wait()
}