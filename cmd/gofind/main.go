package main

import (
	"flag"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

func main() {
	var name string
	var finalPath string
	filePath := "."
	flag.StringVar(&name, "name", "", "file name is required")
	flag.Parse()

	// collecting the non-flag argument (only the first one other will be ignored)
	args := flag.Args()
	if len(args) >= 1 {
		filePath = args[0]
	}

	// calculating and checking the path
	hasDotSlash := filePath == "." || (len(filePath) >= 2 && filePath[:2] == "./")

	filepath.WalkDir(filePath, func(path string, d fs.DirEntry, err error) error {

		if err != nil {
			fmt.Fprint(os.Stderr, "error:", err)
			return nil
		}

		// checking the path prefix
		if hasDotSlash && path != "." {
			finalPath = "./" + path
		} else {
			finalPath = path
		}

		// if name flag is not provided then print all file of
		// current directory
		if name == "" {
			fmt.Println(finalPath)
		} else {

			// matching
			isMatch, err := filepath.Match(name, d.Name())
			if err != nil {
				fmt.Fprint(os.Stderr, "error:", err)
			}

			if isMatch {
				fmt.Println(finalPath)
				return nil
			}
		}

		return nil
	})

}
