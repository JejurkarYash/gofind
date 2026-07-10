package main

import (
	"flag"
	"fmt"
)

func main() {
	var name string

	flag.StringVar(&name, "name", "", "file name is required")
	flag.Parse()

	// collecting the non-flag argument (only the first one other will ignored)
	filePath := flag.Args()[0]

	fmt.Println("name: ", name)
	fmt.Println("path : ", filePath)
}
