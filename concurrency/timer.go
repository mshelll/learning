package main

import (
	"fmt"
	"time"
)


func main() {

	timer1 := time.NewTimer(2*time.Second)

	<-timer1.C  // Wait for timer1 aka 2 secs

	fmt.Println("timer1 fired")

	timer2 := time.NewTimer(3*time.Second)

	go func() {

		<-timer2.C  // *.C is the builtin channel
		fmt.Println("timer2 fired")
	}()

	stopped := timer2.Stop()
	if stopped {
		fmt.Println("timer2 stopped before Firing")
	}

	time.Sleep(4*time.Second)
}