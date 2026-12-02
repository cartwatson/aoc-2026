package main

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func parseInputFile() []byte {
	// parse list
	input := os.Args[1] // ASSUMES: go run ./day2 ./day2/input.txt
	path := filepath.Join(input)
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return data
}

func programMovement(program string) int {
	waypoints := []byte("roygbv")
	curr := 'r'
	movement := 0
	for _, next := range program {
		// find distance from curr position to next
		currIdx := bytes.IndexAny(waypoints, string(curr))
		nextIdx := bytes.IndexAny(waypoints, string(next))

		// avoid newlines & non-waypoint chars #preventingElfTypos
		if nextIdx == -1 {
			continue
		}

		if nextIdx <= currIdx {
			nextIdx += 6
		}

		movement += nextIdx - currIdx
		curr = next
	}
	return movement
}

func main() {
	// ----- PART 1 -----
	programP1 := string(parseInputFile())
	fmt.Println("P1: ", programMovement(programP1))

	// ----- PART 2 -----
	// count how many of each waypoint in program
	counts := map[rune]int{'r': 0, 'o': 0, 'y': 0, 'g': 0, 'b': 0, 'v': 0}
	for _, next := range programP1 {
		counts[next] += 1
	}

	// rebuild program
	var programP2 strings.Builder
	for _, r := range "rvbgyo" {
		v := counts[rune(r)]
		for range v {
			_, _ = programP2.WriteRune(rune(r))
		}
	}

	fmt.Println("P2: ", programMovement(programP2.String()))
}
