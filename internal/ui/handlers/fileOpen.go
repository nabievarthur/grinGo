package handlers

import "github.com/sqweek/dialog"

func OpenFileDialog() (string, error) {
	fileName, err := dialog.File().
		Filter("SQL File", "sql").
		Title("Выберите файл SQL").
		Load()
	if err != nil {
		return "", err
	}
	return fileName, nil
}
