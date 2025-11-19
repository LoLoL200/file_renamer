package renamer

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// rename file
func renameFile(filePath string, newName string) {
	dir := filepath.Dir(filePath)
	newPath := filepath.Join(dir, newName)

	err := os.Rename(filePath, newPath)
	if err != nil {
		fmt.Printf("Помилка при перейменуванні '%s': %v\n", filePath, err)
		return
	}

	fmt.Printf("%s → %s\n", filePath, newPath)
}

// Adds characters to the beginning of a file name.
func Prefix(files []string, prefix string) {
	for _, filePath := range files {
		base := filepath.Base(filePath)
		renameFile(filePath, prefix+base)
	}
}

// Adds characters to the end of a file name.
func Suffix(files []string, suffix string) {
	for _, filePath := range files {
		filename := filepath.Base(filePath)
		ext := filepath.Ext(filename)
		base := strings.TrimSuffix(filename, ext)
		renameFile(filePath, base+suffix+ext)
	}
}

// Change file name
func Replace(files []string, replace string) {
	counter := 1
	for _, filePath := range files {
		ext := filepath.Ext(filePath)
		newName := fmt.Sprintf("%s_%03d%s", replace, counter, ext)
		counter++
		renameFile(filePath, newName)
	}
}

// Change extension
func Extension(files []string, extension string) {
	for _, filePath := range files {
		filename := filepath.Base(filePath)
		ext := filepath.Ext(filename)
		base := strings.TrimSuffix(filename, ext)
		renameFile(filePath, base+extension)
	}
}

// Convert to lowercase
func Lowercase(files []string) {
	for _, filePath := range files {
		renameFile(filePath, strings.ToLower(filepath.Base(filePath)))
	}
}

// Convert to uppercase
func Uppercase(files []string) {
	for _, filePath := range files {
		renameFile(filePath, strings.ToUpper(filepath.Base(filePath)))
	}
}
