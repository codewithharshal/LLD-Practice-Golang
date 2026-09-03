package main

type Ak47Factory struct{}

func (a *Ak47Factory) createGun() IGun {
	return &Ak47{}
}
