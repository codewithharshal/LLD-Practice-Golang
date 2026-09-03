package main

type State interface {
	addItem(int) error
	requestedItem() error
	insertMoney(money int) error
	dispenseItem() error
}
