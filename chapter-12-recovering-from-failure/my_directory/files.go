package main

import (
	"fmt"
	"io/ioutil"
	"path/filepath"
)

func reportPanic() {
	p := recover()
	if p == nil {
		return
	}
	err, ok := p.(error)
	if ok {
		fmt.Println(err)
	} else {
		panic(p)
	}
}

// Scans through a directory and return all the files and subdir contents
func scanDirectory(path string) {
	files, err := ioutil.ReadDir(path)
	if err != nil {
		panic(err)
	}

	for _, file := range files {
		filePath := filepath.Join(path, file.Name())

		if file.IsDir() {
			scanDirectory(filePath)

		} else {

			fmt.Println(filePath)
		}
	}

}

func main() {
	defer reportPanic()
	// panic("Some other  issue")
	scanDirectory("C:/Users/abuba/Desktop/head-first-go/chapter-11-interfaces")
}
