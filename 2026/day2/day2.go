package main

import (
	"cmp"
	"fmt"
	"os"
	"slices"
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
	steps := lines[0]

	pos := "r"
	dist := 0

	positions := []string{"r", "o", "y", "g", "b", "v"}

	m := make(map[string]int, len(positions))
	for i, pos := range positions {
		m[pos] = i
	}

	for _, s := range steps {
		step := string(s)

		if m[pos] < m[step] {
			dist += m[step] - m[pos]
		} else {
			dist += 6 - (m[pos] - m[step])
		}

		pos = positions[dist%6]
	}

	fmt.Println(dist)

	runes := []rune(steps)

	slices.SortFunc(runes, func(a, b rune) int {
		return cmp.Compare(m[string(a)], m[string(b)])
	})

	steps = string(runes)

	i := strings.LastIndex(steps, "r")

	tail := []rune(steps[i+1:])
	slices.Reverse(tail)

	steps = steps[:i+1] + string(tail)

	pos = "r"
	dist = 0

	for _, s := range steps {
		step := string(s)

		if m[pos] < m[step] {
			dist += m[step] - m[pos]
		} else {
			dist += 6 - (m[pos] - m[step])
		}

		pos = positions[dist%6]
	}

	fmt.Println(dist)
}
