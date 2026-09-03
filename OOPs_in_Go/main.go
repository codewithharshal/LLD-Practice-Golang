package main

import "fmt"

// Package level encapsulation in go
type Person struct {
	FirstName string
	LastName  string
	Age       int
}

// Direct func for contructure there is no concept of contructur in go

// Interface
// Polymorphism
// Composition
// Comparable

func (p Person) Walk() string {
	return p.FirstName + p.LastName + "Likes walking"
}

func main() {
	p := Person{
		FirstName: "Harshal",
		LastName:  "Sewatkar",
		Age:       22,
	}
	s := p.Walk()
	// p1 := Person{
	// 	FirstName: "Harshal 2",
	// 	LastName:  "Sewatkar 2",
	// 	Age:       22,
	// }
	fmt.Print(p, s)
}
