package main

import (
	"fmt"
	"time"
)


func fizz(f, b chan int) {

	for i:=0; i < 5; i++ {

		<- f
		fmt.Printf("%d Fizz \n", i)
		b <- 1
	}

}


func buzz(f, b chan int) {

	for i:=0; i < 5; i++ {

		<-b

		fmt.Printf("%d Buzz \n", i)
		f <- 1
	}

}


func main() {

	unbuf := make(chan int)

	buf := make(chan int, 1)


	fmt.Printf("\n Buf len : %d cap : %d \n", len(buf), cap(buf))
	fmt.Printf("\n UnBuf len : %d cap : %d \n", len(unbuf), cap(unbuf))


	fmt.Println("Send to Buf")
	buf <- 1

	_ = unbuf 
	fmt.Println("Send to Unbuf")
	//unbuf <- 1

	ch := make(chan int, 1)

	_ = ch

	f := make(chan int, 1)
	b := make(chan int, 1)
	
	
	go fizz(f, b)
	go buzz(f, b)

	b <- 1


	time.Sleep(time.Second)

}