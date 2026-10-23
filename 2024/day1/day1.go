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
	}

	return strings.Split(string(data), "\n")
}

func p1() {
	lines := readInputFile()

	var lefts []int
	var rights []int

	for _, line := range lines {
		if len(line) == 0 {
			continue
		}

		split := strings.Fields(line)

		left, _ := strconv.Atoi(split[0])
		right, _ := strconv.Atoi(split[1])

		lefts = append(lefts, left)
		rights = append(rights, right)
	}

	sort.Ints(lefts)
	sort.Ints(rights)

	var sum int

	for i := 0; i < len(lefts); i++ {
		diff := lefts[i] - rights[i]

		if diff < 0 {
			diff = -diff
		}

		sum += diff
	}

	fmt.Println(sum)
}

func p2() {
	lines := readInputFile()

	lefts := make([]int, 0, len(lines))
	rights := make(map[int]int, len(lines))

	for _, line := range lines {
		if len(line) == 0 {
			continue
		}

		split := strings.Fields(line)

		left, _ := strconv.Atoi(split[0])
		right, _ := strconv.Atoi(split[1])

		lefts = append(lefts, left)
		rights[right]++
	}

	sum := 0

	for _, left := range lefts {
		sum += left * rights[left]
	}

	fmt.Println(sum)
}

func main() {
	p1()
	p2()
}
