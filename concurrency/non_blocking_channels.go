package main

import (
	"fmt"
)


func main() {

	ch1 := make(chan int)

	select {

	case msg := <-ch1:
		fmt.Printf("Got msg  from ch1: %d", msg)
	default:
		fmt.Println("No Msg Recvd")
	}


	ch2 := make(chan int)

	select {
	case ch2<- 1:  // Send Failed because there is no Buffer...
		fmt.Printf("Send msg to ch2")
	default:
		fmt.Println("No Msg Send")
	}


	select {
	case msg := <-ch2:
		fmt.Printf("Got msg from ch2 : %d", msg)
	default:
		fmt.Println("No Msg Recvd")
	}
}

