package main

import "fmt"

type Customer struct {
	id string
}

func (c *Customer) update(itemsName string) {
	fmt.Printf("Sending email to customer %s for item %s\n", c.id, itemsName)
}

func (c *Customer) getID() string {
	return c.id
}
