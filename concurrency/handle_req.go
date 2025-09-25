package main


import (
	"fmt"
	//"time"
	"sync"
)

var sem = make(chan int, 1)

var wg sync.WaitGroup

var clientRequests = make(chan *Request)

var quit = make(chan bool)


type Request struct {

	args []int
	f func([]int) int
	result chan int
}

func handle(id int, queue chan *Request) {

	fmt.Printf("\nopen handle : %d", id)

	for req := range(queue) {

		req.result <- req.f(req.args)
	}

	fmt.Printf("\nclose handle : %d", id)

	wg.Done()
}

func sum(ip []int) (s int) {

	s = 0
	for _, elem := range(ip) {
		s += elem
	}
	return
}

func Serve() {

	for i:=0 ; i < 5; i++ {
		wg.Add(1)
		go handle(i, clientRequests)
	}
	<- quit
	close(clientRequests)
	wg.Done()
}


func Client() {

	for i:=0; i< 10; i++ {
		req := &Request{[]int{3, 4, 5}, sum, make(chan int)}

		clientRequests <- req

		result := <- req.result
		fmt.Printf("\nReceived result: %d\n", result)
	}

	quit <- true
	wg.Done()
}


func main() {

	wg.Add(2)

	go Serve()

	go Client()


	wg.Wait()

	//time.Sleep(time.Millisecond)	
}