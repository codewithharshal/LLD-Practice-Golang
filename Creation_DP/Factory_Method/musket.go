package main

type Musket struct{}

func (m *Musket) getName() string {
	return "Musket"
}

func (m *Musket) getPower() int {
	return 50
}
