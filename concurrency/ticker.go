package main

import (
	"fmt"
	"time"
)

func main() {

	quit := make(chan bool, 1)
	ticker1 := time.NewTicker(time.Second)
	i := 1

	go func() {
		for {

			select {

			case <-ticker1.C:
				fmt.Printf("Tick %d \n", i)
				i += 1
			case <-quit:
				fmt.Println("quit")
				break
			}
		}
	}()

	time.Sleep(10*time.Second) // If you want to wait for something Just Sleep 

	ticker1.Stop()

	fmt.Println("Ticker Stopped")


	quit <- true
}