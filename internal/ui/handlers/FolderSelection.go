package handlers

import "fmt"

// FolderSelection Обработчик выбора папки

func FolderSelection() (string, error) {
	folderPath, err := OpenFolderDialog()
	if err != nil {
		fmt.Println("Error selecting folder:", err.Error())
		return "", err
	}
	return folderPath, nil
}
