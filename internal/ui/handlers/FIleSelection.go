package handlers

import "fmt"

// FileSelection Обработчик выбора файла

func FileSelection() (string, error) {
	filePath, err := OpenFileDialog()
	if err != nil {
		fmt.Println("Error selecting file:", err.Error())
		return "", err
	}
	return filePath, nil
}
