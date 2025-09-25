package main

import (
	"fmt"
	"sync"
	"time"
)

type Cache struct {

	lkp map[string]string
	mux sync.RWMutex
}

func(c *Cache) Set(key, val string) {

	c.mux.Lock()
	defer c.mux.Unlock()

	c.lkp[key] = val
}

func(c *Cache) Get(key string) string {
	c.mux.RLock()
	defer c.mux.RUnlock()
	val, ok := c.lkp[key]
	if ok {
		return val
	}
	return "empty"

}

var cache = Cache{lkp: make(map[string]string)}

func Setter(key, val string) string{

	cache.Set(key, val)
	return ""
}


func main() {

	var wg sync.WaitGroup

	wg.Add(6)

	for i:=0; i < 3; i++  {



		key, val := fmt.Sprintf("key%d", i), fmt.Sprintf("val%d", i)
		go func(key, val string) {
			defer wg.Done()
			cache.Set(key, val)
		}(key, val)
	}


	for i:=0; i < 3; i++  {

		key := fmt.Sprintf("key%d", i)
		go func(key string) {
			defer wg.Done()
			fmt.Println(cache.Get(key))
		}(key)
	}

	_ = time.Sleep
	//time.Sleep(time.Second)
	wg.Wait()
}
