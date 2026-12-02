package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

func readInputFile() []string {
	data, err := os.ReadFile("./input.txt")

	if err != nil {
		fmt.Println("Error reading file:", err)

		return nil
	}

	text := strings.TrimSuffix(string(data), "\n")

	if text == "" {
		return nil
	}

	return strings.Split(text, "\n")
}

func main() {
	lines := readInputFile()

	counts := map[string]int{}

	for _, line := range lines {
		counts[line]++
	}

	keys := make([]string, 0, len(counts))

	for k := range counts {
		keys = append(keys, k)
	}

	sort.Slice(keys, func(i, j int) bool {
		return counts[keys[i]] > counts[keys[j]]
	})

	x, _ := strconv.Atoi(keys[0])
	y, _ := strconv.Atoi(keys[1])
	z, _ := strconv.Atoi(keys[2])

	fmt.Println(x * y * z)

	sort.Slice(keys, func(i, j int) bool {
		return counts[keys[i]] < counts[keys[j]]
	})

	x, _ = strconv.Atoi(keys[0])
	y, _ = strconv.Atoi(keys[1])
	z, _ = strconv.Atoi(keys[2])

	fmt.Println(x * y * z)
}
