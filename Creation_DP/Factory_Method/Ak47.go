package main

type Ak47 struct{}

func (a *Ak47) getName() string {
	return "AK47"
}

func (a *Ak47) getPower() int {
	return 70
}
