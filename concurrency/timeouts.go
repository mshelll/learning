package main


import (
	"fmt"
	"time"
	"sync"
)


func main() {

	var wg sync.WaitGroup

	ch := make(chan int, 1)

	wg.Add(1)
	go func() {
		time.Sleep(2*time.Second)
		ch <- 1
	}()

	select {

	case val := <- ch:
		fmt.Printf("\n Recv from ch val : %d \n", val)
	case <-time.After(4*time.Second):
		fmt.Println("Timed Out waiting for ch After 1 Second")
	}


	wg.Done()
}