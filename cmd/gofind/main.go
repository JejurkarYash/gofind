package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	var name string
	var content string
	filePath := "."
	flag.StringVar(&name, "name", "", "file name is required")
	flag.StringVar(&content, "content", "", "content is missing")
	flag.Parse()

	// collecting the non-flag argument (only the first one other will be ignored)
	args := flag.Args()
	if len(args) >= 1 {
		filePath = args[0]
	}

	// finding the file
	err := findFile(os.Stdout, os.Stderr, filePath, name, content)

	if err != nil {
		fmt.Println(err)
	}

}

func findFile(out io.Writer, errOut io.Writer, filePath string, name string, content string) error {

	// calculating and checking the path
	hasDotSlash := filePath == "." || (len(filePath) >= 2 && filePath[:2] == "./")

	fileErr := filepath.WalkDir(filePath, func(path string, d fs.DirEntry, err error) error {

		// step 1 :check error
		if err != nil {
			fmt.Fprintln(errOut, "error:", err)
			return nil
		}

		// adding path prefix
		var finalPath string
		if hasDotSlash && path != "." {
			finalPath = "./" + path
		} else {
			finalPath = path
		}

		// step 2 : name check
		if name != "" {
			isMatch, matchErr := filepath.Match(name, d.Name())
			if matchErr != nil {
				return fmt.Errorf("invalid name pattern:%w", matchErr)
			}

			if !isMatch {
				return nil
			}
		}

		// step 3 : content check
		if content != "" {
			if d.Type().IsRegular() {
				searchInFileErr := searchInFile(out, path, content)
				if searchInFileErr != nil {
					return searchInFileErr
				}
			}
			return nil
		}
		fmt.Fprintln(out, finalPath)
		return nil
	})

	return fileErr
}

func searchInFile(out io.Writer, path string, content string) error {
	// opening file
	file, openFileErr := os.Open(path)

	if openFileErr != nil {
		return fmt.Errorf("error opening file:%w", openFileErr)
	}

	// close file
	defer file.Close()

	// reading file
	scanner := bufio.NewScanner(file)

	lineNo := 1

	for scanner.Scan() {
		line := scanner.Text()

		// print only matching lines
		if strings.Contains(line, content) {
			fmt.Fprintf(out, "%s:line:%d:%s\n", path, lineNo, line)
		}
		lineNo += 1
	}

	return nil

}
