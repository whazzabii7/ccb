package main

import (
	"fmt"
	"os"
	"strings"
	"path/filepath"
)

var BasePath string

func worker(search, replace string, files, results chan os.DirEntry) {}

func fullPath(name string) string {
	return filepath.Join(BasePath, name)
}

func main(){
	BasePath = "./testdata/single"
	files, err := os.ReadDir(BasePath)
	if err != nil {
		fmt.Printf("Failed: %v", err)
		return
	}
	//files := make(chan os.DirEntry, 100)
	for _, file := range files {
		fmt.Printf("%s\n", file.Name())
	}
	oldName := files[0].Name()
	newName := strings.ReplaceAll(oldName, "CCL", "GLE")
	err = os.Rename(fullPath(oldName), fullPath(newName))
	if err != nil {
		fmt.Printf("Failed: %v", err)
		return
	}
	files, err = os.ReadDir(BasePath)
	if err != nil {
		fmt.Printf("Failed: %v", err)
		return
	}
	for _, file := range files {
		fmt.Printf("%s\n", file.Name())
	}
}
