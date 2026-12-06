package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"maps"
	"os"
	"slices"
	"strconv"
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

	idCounts := make(map[int]int)
	for {
		line, err := reader.ReadString('\n')
		if len(line) > 0 {
			// Process line (note: includes '\n' unless at EOF without newline)
			num, err := strconv.Atoi(line[:len(line)-1])
			if err != nil {
				log.Fatal(err)
			}
			_, exists := idCounts[num]
			if exists {
				idCounts[num] = idCounts[num] + 1
			} else {
				idCounts[num] = 1
			}
		}
		if err == io.EOF {
			break
		}
		if err != nil {
			// Handle actual I/O error
			break
		}
	}

	// Iterate over an array of keys and apply a function that compares values
	sortedKeys := slices.SortedFunc(maps.Keys(idCounts), func(a, b int) int {
		return idCounts[b] - idCounts[a]
	})

	var accum int
	for i := 0; i < 5; i++ {
		fmt.Printf("Key %v: %v Value %v: %v\n", (i + 1), sortedKeys[i], (i + 1), idCounts[sortedKeys[i]])
		if i == 0 {
			accum = sortedKeys[i]
		} else if i < 3 {
			accum = accum * sortedKeys[i]
		}
	}
	fmt.Printf("Flag: %v", accum)
}
