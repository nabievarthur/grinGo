package app

import (
	"gringo/internal/ui/window"

	"fyne.io/fyne/v2/app"
)

func Run() {
	//os.Setenv("FYNE_THEME", "light")
	a := app.New()
	w := window.NewMainWindow(a)
	w.ShowAndRun()
}
