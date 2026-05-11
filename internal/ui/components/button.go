package components

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/widget"
)

type ButtonVariant int

const (
	Medium ButtonVariant = iota
	High
	Low
	Danger
	Warning
	Success
)

func NewButton(label string, variant ButtonVariant, icon fyne.Resource, onTap func()) *widget.Button {
	btn := widget.NewButtonWithIcon(label, icon, onTap)

	switch variant {
	case Medium:
		btn.Importance = widget.MediumImportance
	case High:
		btn.Importance = widget.HighImportance
	case Low:
		btn.Importance = widget.LowImportance
	case Danger:
		btn.Importance = widget.DangerImportance
	case Warning:
		btn.Importance = widget.WarningImportance
	case Success:
		btn.Importance = widget.SuccessImportance
	}

	return btn
}
