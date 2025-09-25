package main

import (
	"fmt"
	"sync"
)

var ch = make(chan int, 1)


func fib() {

	a := 0
	b := 1

	c := 0

	for range 10 {

		c = a + b

		ch <- c

		
		a = b
		b = c
	}

	close(ch)
}


func main() {

	var wg sync.WaitGroup

	
	wg.Go(fib)

	for elem := range(ch) {
		fmt.Println(elem)
	}
	



	wg.Wait()
}