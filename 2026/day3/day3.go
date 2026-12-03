package main

import (
	"fmt"
	"os"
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

type position struct {
	x, y int
}

func main() {
	lines := readInputFile()

	count := 0

	var positions []position

	m := make(map[position]bool)

	for y := range lines {
		for x := range lines[y] {
			if lines[y][x] == '#' {
				positions = append(positions, position{x, y})

				m[position{x, y}] = false
			}
		}
	}

	for i := range positions {
		for j := i + 1; j < len(positions); j++ {
			a, b := positions[i], positions[j]

			if a.y != b.y {
				break
			}

			d := b.x - a.x

			_, ok1 := m[position{a.x, a.y + d}]
			_, ok2 := m[position{b.x, b.y + d}]

			if ok1 && ok2 {
				count++
			}
		}
	}

	fmt.Println(count)

	count = 0

	for i := range positions {
		for j := range positions {
			if i == j {
				continue
			}

			a, b := positions[i], positions[j]

			dx, dy := b.x-a.x, b.y-a.y
			rx, ry := -dy, dx

			_, ok1 := m[position{a.x + rx, a.y + ry}]
			_, ok2 := m[position{b.x + rx, b.y + ry}]

			if ok1 && ok2 {
				count++
			}
		}
	}

	fmt.Println(count / 4)
}
