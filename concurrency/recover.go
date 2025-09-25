package main

import (
	"fmt"
)


func divide(num, denum int) int {


	defer func(){

		if r := recover() ; r != nil {
			fmt.Printf("Inside defer : %s", r)
		}
	}()

	if denum == 0 {
		panic("Not Allowed by zero")
	}

	return num/denum

}

func main() {

	divide(5, 0)
}

