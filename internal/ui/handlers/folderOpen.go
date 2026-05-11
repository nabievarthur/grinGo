package handlers

import "github.com/sqweek/dialog"

func OpenFolderDialog() (string, error) {
	folderPath, err := dialog.Directory().Title("Выберите папку с файлами SQL").Browse()
	if err != nil {
		return "", err
	}
	return folderPath, nil
}
