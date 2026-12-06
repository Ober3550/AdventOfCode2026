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
	"strings"
)

func Day1(file *os.File) {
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
		return idCounts[a] - idCounts[b]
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
	fmt.Printf("Flag: %v\n", accum)
}

func Day2(file *os.File) {
	instructions := map[string]int{
		"r": 0,
		"o": 1,
		"y": 2,
		"g": 3,
		"b": 4,
		"v": 5,
	}

	instructionCounts := make(map[string]int)

	accum := 0
	prev := 'r'
	prevIdx := 0

	reader := bufio.NewReader(file)
	for {
		curr, _, err := reader.ReadRune()
		if err == io.EOF {
			break
		}
		if err != nil {
			panic(err)
		}
		if curr == '\n' {
			break
		}

		jmp := 0
		currIdx := instructions[string(curr)]
		_, exists := instructionCounts[string(curr)]
		if exists {
			instructionCounts[string(curr)] = instructionCounts[string(curr)] + 1
		} else {
			instructionCounts[string(curr)] = 1
		}

		// If previous instruction matches current add 6
		if prev == curr {
			jmp = 6
		} else if currIdx < prevIdx {
			jmp = (6 - prevIdx) + currIdx
		} else {
			jmp = (currIdx - prevIdx)
		}

		//fmt.Printf("Curr: %c Next: %c Dist: %v\n", prev, curr, jmp)
		accum = accum + jmp
		prev = curr
		prevIdx = currIdx
	}

	fmt.Printf("Robot took %v steps\n", accum)

	order := "rvbgyo"
	count := 1
	reordered := ""
	prev = 'r'
	for _, r := range order {
		instruction, exists := instructionCounts[string(r)]
		if exists {
			count = count + 5 + 6*(instruction-1)
			reordered = reordered + strings.Repeat(string(r), instructionCounts[string(r)])
		} else {
			fmt.Printf("Missing rune: %c\n", r)
			count = count - 1
		}
	}
	fmt.Printf("Instruction Counts: %v\n", instructionCounts)
	fmt.Printf("Rearranged Count: %v\n", count)

	fmt.Println(reordered)
}

func main() {
	// Select target directory from args
	dir := os.Args[1]
	fmt.Printf("%v\n", dir)
	filename := dir + "/input.txt"

	// Create the file and get the *os.File handle
	file, err := os.Open(filename)
	if err != nil {
		log.Fatal(err)
	}
	// Ensure the file handle is closed when the function exits
	defer file.Close()
	fmt.Println("Opened file: ", filename)

	if dir == "Day1" {
		Day1(file)
	}
	if dir == "Day2" {
		Day2(file)
	}
}
