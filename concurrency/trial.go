package main

import (
	"fmt"
)


func main() {


	var ch1 chan int

	ch1 <- 1

	var ch = make(chan int)



	go func(ch1 chan int) {
		_, ok := <-ch
		fmt.Println(ok)
	}(ch)

	ch <- 1
}