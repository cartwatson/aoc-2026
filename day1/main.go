package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func parseInputFile() []byte {
	// parse list
	input := os.Args[1] // ASSUMES: go run ./day1 ./day1/input.txt
	path := filepath.Join(input)
	data, err := os.ReadFile(path)
	if err != nil {
		panic(err)
	}
	return data
}

func main() {
	data := parseInputFile()
	inputList := strings.SplitSeq(string(data), "\n")

	// turn list into map of `seen_values: count`
	values := make(map[string]int)
	for num := range inputList {
		if num == "" {
			continue
		}

		count, ok := values[num]
		if ok {
			values[num] = count + 1
		} else {
			values[num] = 1
		}
	}

	type kv struct {
		Key   string
		Value int
	}

	var ss []kv
	for k, v := range values {
		ss = append(ss, kv{k, v})
	}

	// ----- PART 1 -----
	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value > ss[j].Value
	})

	// DEBUG
	// for _, val := range ss {
	// 	fmt.Println(val.Key)
	// 	fmt.Println(val.Value)
	// }
	// DEBUG

	// multiply and profit
	answer := 1
	for _, val := range ss[0:3] {
		num, _ := strconv.Atoi(val.Key)
		answer *= int(num)
	}

	fmt.Println("P1: ", answer)

	// ----- PART 2 -----
	// reverse list
	sort.Slice(ss, func(i, j int) bool {
		return ss[i].Value < ss[j].Value
	})

	answer = 1
	for _, val := range ss[0:3] {
		num, _ := strconv.Atoi(val.Key)
		answer *= int(num)
	}
	fmt.Println("P2: ", answer)
}
