package model

import (
	"fileRenamer/config"
	"fileRenamer/renamer"
	"fmt"
)

// Menu of this application
func MenuApplication() {

	for {
		//Start CLI aplication
		fmt.Println("=== File Renamer v1.0 ===")
		//
		dir := config.DirectoryCheck("Вкажіть директорію для перейменування (наприклад, ./test_files/): ")
		//
		fmt.Println("Вкажіть шаблон файлів (наприклад, *.jpg):")
		pattern := config.GetTextInput(">")
		files, err := config.SearchFile(dir, pattern)
		if err != nil {
			fmt.Println("Помилка:", err)
			return
		}

		// Found files
		fmt.Println("=== Знайдені файли ===")
		for _, f := range files {
			fmt.Println(f)
		}

		// Select an action
		fmt.Println("Оберіть дію (prefix, suffix, replace, extension, lowercase, uppercase):")

		action := config.GetTextInput(">")
		switch action {
		//
		case "prefix":
			fmt.Println("Введіть значення для додавання як префікс:")
			prefix := config.GetTextInput(">")
			renamer.Prefix(files, prefix)
		//
		case "suffix":
			fmt.Println("Введіть значення для додавання як суфікс:")
			suffix := config.GetTextInput(">")
			renamer.Suffix(files, suffix)
		//
		case "replace":
			fmt.Println("Введіть значення для додавання як замінити:")
			replace := config.GetTextInput(">")
			renamer.Replace(files, replace)
		//
		case "extension":
			fmt.Println("Введіть значення для додавання як розширення:")
			extension := config.GetTextInput(">")
			renamer.Extension(files, extension)
		//
		case "lowercase":
			fmt.Println("Введіть значення для додавання як малі регістри:")

			renamer.Lowercase(files)
		//
		case "uppercase":
			fmt.Println("Введіть значення для додавання як великі регістри:")
			renamer.Uppercase(files)

		default:
			fmt.Println("Ви вели некоректно або не правильно, спробуйте ще раз")
		}

		config.Exit()
	}

}
