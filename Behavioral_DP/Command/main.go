package main

func main() {
	tv := &Tv{}

	OnCommand := &OnCommand{
		device: tv,
	}

	OffCommand := &OffCommand{
		device: tv,
	}

	onButton := &Button{
		command: OnCommand,
	}
	onButton.press()

	offButton := &Button{
		command: OffCommand,
	}
	offButton.press()
}
