package config

import (
	"bufio"

	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// Search files
func SearchFile(path string, pattern string) ([]string, error) {
	// Checking the directory for correctness
	if !strings.HasPrefix(path, ".") {
		return nil, fmt.Errorf("каталог повинен починатися з '.'")
	}

	var files []string

	// Scanning the catalog
	err := filepath.Walk(path,
		func(p string, info fs.FileInfo, err error) error {
			if err != nil {
				return err
			}
			// Skipping directories
			if info.IsDir() {
				return nil
			}

			// Checking if the name fits the template
			match, err := filepath.Match(pattern, info.Name())
			if err != nil {
				return err
			}
			if match {
				files = append(files, p)
			}
			return nil
		},
	)

	// Cheking if the errors
	if err != nil {
		return nil, err
	}

	// Cheking if the files
	if len(files) == 0 {
		return nil, fmt.Errorf("файлів за шаблоном '%s' не знайдено", pattern)
	}

	return files, nil
}

// Text input function for users
func GetTextInput(prompt string) string {
	var reader = bufio.NewReader(os.Stdin)
	fmt.Print(prompt)
	text, _ := reader.ReadString('\n')
	return strings.TrimSpace(text)

}

func DirectoryCheck(prompt string) string {
	for {
		fmt.Println(prompt)
		dir := GetTextInput(">")

		info, err := os.Stat(dir)

		// Directory does not exist
		if os.IsNotExist(err) {
			fmt.Println("Директорії не існує, спробуйте ще раз.", err)
			continue
		}

		// Other error
		if err != nil {
			fmt.Println("Помилка під час перевірки директорії:", err)
			continue
		}

		// Exists but is not a directory
		if !info.IsDir() {
			fmt.Println("Шлях існує, але це не директорія, спробуйте ще раз.", err)
			continue
		}

		// Valid directory
		return dir
	}

}

func Exit() {
	fmt.Printf("Хочите продовжити чи завершити программу?")
	yesNO := GetTextInput(">")
	switch yesNO {
	case "Yes", "YES", "yes", "yEs", "yeS", "YeS":
		break

	case "No", "NO", "no":
		fmt.Printf("Допобачення")
		return
	}

}
