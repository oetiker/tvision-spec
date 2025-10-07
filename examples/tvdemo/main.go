package main

import (
	"os"

	"github.com/oetiker/tvision-go/tvision"
)

func main() {
	// Initialize screen
	screen := tvision.NewTScreen()

	// Create and run the demo application
	app := NewTVDemo(screen, os.Args[1:])
	app.Run()

	// Application has exited
	os.Exit(0)
}
