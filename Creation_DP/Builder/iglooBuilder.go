package main

type IgoolBuilder struct {
	windowType string
	doorType   string
	floor      int
}

func newIglooBuilder() *IgoolBuilder {
	return &IgoolBuilder{}
}

func (b *IgoolBuilder) setWindowType() {
	b.windowType = "Snow Window"
}

func (b *IgoolBuilder) setDoorType() {
	b.doorType = "Snow Door"
}

func (b *IgoolBuilder) setNumFloor() {
	b.floor = 1
}

func (b *IgoolBuilder) getHouse() House {
	return House{
		doorType:   b.doorType,
		windowType: b.windowType,
		floor:      b.floor,
	}
}
