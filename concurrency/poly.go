package main

import (
	"fmt"
	
)


type Animal interface {

	MakeSound() string
}




type Dog struct {
	name string
}

type Cat struct {
	name string
}

func (d Dog) MakeSound() string {

	return "bow"
}


func (c *Cat) MakeSound() string {

	return "meow"
}

func MakeSound(a Animal) {
	fmt.Println(a.MakeSound())
}

// Composite Interfaces 

type Bird interface {

	fly() string
}

type Sparrow interface {

	Animal
	Bird
}




func main() {

	d := Dog{"dog1"}

	c := Cat{"cat1"}

	MakeSound(d)
	MakeSound(&c)
}