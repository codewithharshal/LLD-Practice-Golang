package main

import "fmt"

type WindowAdapter struct {
	WindowMachine *Windows
}

func (w *WindowAdapter) InsertIntoLightningPort() {
	fmt.Println("Adpater convert lightning signal to usb.")
	w.WindowMachine.InsertIntoLightningPort()
}
