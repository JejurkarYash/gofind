package main

import (
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

func main() {

	var name string
	filePath := "."
	flag.StringVar(&name, "name", "", "file name is required")
	flag.Parse()

	// collecting the non-flag argument (only the first one other will be ignored)
	args := flag.Args()
	if len(args) >= 1 {
		filePath = args[0]
	}

	// finding the file
	err := findFile(os.Stdout, os.Stderr, filePath, name)

	if err != nil {

		fmt.Println(err)
	}

}

func findFile(out io.Writer, errOut io.Writer, filePath string, name string) error {

	// calculating and checking the path
	hasDotSlash := filePath == "." || (len(filePath) >= 2 && filePath[:2] == "./")

	fileErr := filepath.WalkDir(filePath, func(path string, d fs.DirEntry, err error) error {
		var finalPath string

		// handling error while opening files/folders
		if err != nil {
			fmt.Fprintln(errOut, "error:", err)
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
			fmt.Fprintln(out, finalPath)

		} else {
			// matching
			isMatch, matchErr := filepath.Match(name, d.Name())
			if matchErr != nil {
				return fmt.Errorf("invalid name pattern: %w", matchErr)

			}

			if isMatch {
				fmt.Fprintln(out, finalPath)
				return nil
			}
		}

		return nil
	})

	return fileErr
}
