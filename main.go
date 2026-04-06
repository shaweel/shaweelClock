package main

import (
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/widget"
)

func main() {
	application := app.New()
	window := application.NewWindow("shaweelClock")

	window.SetContent(widget.NewLabel("Hello, shaweelClock world!"))
	window.ShowAndRun()
}
