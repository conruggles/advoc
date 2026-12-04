package main

import (
	"bufio"
	"os"
	"sort"
)

func main() {
	file, err := os.Open("day3/input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	input := make([]string, 0)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		input = append(input, line)
	}

	var part1 int
	var part2 int
	coords := make([]struct{ x, y int }, 0)
	for i := range input {
		for j := range input[i] {
			if input[i][j] != '#' {
				continue
			}

			side := min(len(input)-1-i, len(input[i])-1-j)
			for k := 1; k <= side; k++ {
				if input[i+k][j] == '#' && input[i][j+k] == '#' && input[i+k][j+k] == '#' {
					part1++
				}
			}

			coords = append(coords, struct{ x, y int }{x: j, y: i})
		}
	}
	println(part1)

	coordSet := make(map[struct{ x, y int }]bool, len(coords))
	for _, p := range coords {
		coordSet[p] = true
	}

	squares := make(map[[4]struct{ x, y int }]bool)

	for i := 0; i < len(coords)-1; i++ {
		for j := i + 1; j < len(coords); j++ {
			a, b := coords[i], coords[j]
			dr, dc := b.y-a.y, b.x-a.x

			for _, p := range [][2]int{{-dc, dr}, {dc, -dr}} {
				c := struct{ x, y int }{x: b.x + p[1], y: b.y + p[0]}
				d := struct{ x, y int }{x: a.x + p[1], y: a.y + p[0]}

				if !coordSet[c] || !coordSet[d] {
					continue
				}

				corners := [4]struct{ x, y int }{a, b, c, d}
				sort.Slice(corners[:], func(i, j int) bool {
					if corners[i].y != corners[j].y {
						return corners[i].y < corners[j].y
					}
					return corners[i].x < corners[j].x
				})
				squares[corners] = true
			}
		}
	}

	part2 = len(squares)
	println(part2)
}
