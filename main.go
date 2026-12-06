package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
)

func main() {
	// Select target directory from args
	args := os.Args
	fmt.Printf("%v\n", args[1])
	filename := args[1] + "/input.txt"

	// Create the file and get the *os.File handle
	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	// Ensure the file handle is closed when the function exits
	defer file.Close()
	fmt.Println("Opened file: ", filename)

	// Load file
	reader := bufio.NewReader(file)
	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			// Process line (note: includes '\n' unless at EOF without newline)
			fmt.Print(line)
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			// Handle actual I/O error
			break
		}
	}
}
