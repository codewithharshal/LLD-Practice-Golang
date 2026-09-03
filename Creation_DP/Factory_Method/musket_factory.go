package main

type MusketFactory struct{}

func (m *MusketFactory) createGun() IGun {
	return &Musket{}
}
