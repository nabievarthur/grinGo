package window

import (
	"gringo/internal/ui/pages"

	"fyne.io/fyne/v2"
)

func NewMainWindow(a fyne.App) fyne.Window {
	w := a.NewWindow("grinGO")
	w.SetContent(pages.NewHomePage())
	w.Resize(fyne.NewSize(650, 450))
	return w
}
