package pages

import (
	"gringo/internal/ui/components"
	"gringo/internal/ui/handlers"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/theme"
	"fyne.io/fyne/v2/widget"
)

type HomePageState struct {
	selectedPath      string
	titleSelectedPath *widget.Label
	loadBtn           *widget.Button
}

func NewHomePage() *fyne.Container {
	state := &HomePageState{}

	title := components.NewTitle("Выберите файл или папку для загрузки")
	titleLog := components.NewTitle("Журнал")
	state.titleSelectedPath = components.NewTitle("")
	state.titleSelectedPath.Hide()

	state.loadBtn = components.NewButton(
		"Загрузить",
		components.Success,
		theme.MediaPlayIcon(),
		func() {
			// TODO: Реализовать логику загрузки с state.selectedPath
		})

	state.loadBtn.Disable()

	openFileBtn := components.NewButton(
		"Выбрать файл",
		components.High,
		theme.FileIcon(),
		func() {
			state.handleFileSelection()
		})

	openFolderBtn := components.NewButton(
		"Выбрать папку",
		components.High,
		theme.FolderOpenIcon(),
		func() {
			state.handleFolderSelection()
		})

	topPanel := container.NewVBox(
		title,
		state.titleSelectedPath,
		container.NewPadded(
			container.NewGridWithColumns(2, openFileBtn, openFolderBtn),
		),
		container.NewPadded(state.loadBtn),
	)

	bottPanel := container.NewVBox(titleLog, widget.NewSeparator())

	splitContainer := container.NewVSplit(topPanel, bottPanel)
	splitContainer.SetOffset(0.4)

	return container.NewBorder(nil, nil, nil, nil, splitContainer)
}

func (s *HomePageState) handleFileSelection() {
	if path, err := handlers.FileSelection(); err == nil && path != "" {
		s.selectedPath = path
		s.titleSelectedPath.SetText(path)
		s.titleSelectedPath.Show()
		s.loadBtn.Enable()
	}
}

func (s *HomePageState) handleFolderSelection() {
	if path, err := handlers.FolderSelection(); err == nil && path != "" {
		s.selectedPath = path
		s.titleSelectedPath.SetText(path)
		s.titleSelectedPath.Show()
		s.loadBtn.Enable()
	}
}
