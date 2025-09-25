package main

import (
	"sync"
	"fmt"
	"sync/atomic"
)


func main(){

	var wg sync.WaitGroup

	var atomic_ops atomic.Uint64

	var ops int

	for range 50 {
		wg.Go(
			func(){

				for range 1000 {
					ops += 1
					atomic_ops.Add(1)
				}
			},
		)
	}

	wg.Wait()

	fmt.Println(ops)

	fmt.Println(atomic_ops.Load())
}
