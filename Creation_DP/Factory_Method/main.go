package main

import "fmt"

func main() {
	ak47Factory := &Ak47Factory{}
	ak47 := ak47Factory.createGun()

	fmt.Println(ak47.getName())
	fmt.Println(ak47.getPower())

	musketFactory := &MusketFactory{}
	musket := musketFactory.createGun()

	fmt.Println(musket.getName())
	fmt.Println(musket.getPower())
}
