package main

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
	"strings"
)

func light_bfs(lights map[int]map[int]struct{}, start int) *map[int]int {
	steps := make(map[int]int, len(lights))
	steps[start] = 0

	q := []int{start}

	for i := 0; i < len(q); i++ {
		curr := q[i]

		for n := range lights[curr] {
			if _, ok := steps[n]; !ok {
				steps[n] = steps[curr] + 1
				q = append(q, n)
			}
		}
	}

	return &steps
}

type light_point struct {
	X int
	Y int
}

func transform_point(point light_point, side, orientation int) light_point {
	switch orientation {
	case 0:
		return point
	case 1:
		return light_point{X: point.X, Y: side - point.Y}
	case 2:
		return light_point{X: side - point.X, Y: point.Y}
	case 3:
		return light_point{X: side - point.X, Y: side - point.Y}
	case 4:
		return light_point{X: point.Y, Y: point.X}
	case 5:
		return light_point{X: point.Y, Y: side - point.X}
	case 6:
		return light_point{X: side - point.Y, Y: point.X}
	default:
		return light_point{X: side - point.Y, Y: side - point.X}
	}
}

func light_coordinates(lights map[int]map[int]struct{}) (map[int]light_point, error) {
	corners := make([]int, 0, 4)
	for light, neighbors := range lights {
		if len(neighbors) == 2 {
			corners = append(corners, light)
		}
	}
	if len(corners) != 4 {
		return nil, fmt.Errorf("expected 4 grid corners, found %d", len(corners))
	}
	slices.Sort(corners)

	corner_steps := make(map[int]map[int]int, len(corners))
	for _, corner := range corners {
		corner_steps[corner] = *light_bfs(lights, corner)
	}

	side := 0
	for i, corner := range corners {
		for _, other := range corners[i+1:] {
			distance, ok := corner_steps[corner][other]
			if !ok {
				return nil, fmt.Errorf("grid is disconnected")
			}
			if side == 0 || distance < side {
				side = distance
			}
		}
	}
	if side == 0 {
		return nil, fmt.Errorf("could not determine grid side length")
	}

	origin := corners[0]
	axis_corners := make([]int, 0, 2)
	for _, corner := range corners[1:] {
		if corner_steps[origin][corner] == side {
			axis_corners = append(axis_corners, corner)
		}
	}
	if len(axis_corners) != 2 {
		return nil, fmt.Errorf("could not identify adjacent corners")
	}
	axis_x, axis_y := axis_corners[0], axis_corners[1]

	origin_steps := corner_steps[origin]
	x_steps := corner_steps[axis_x]
	y_steps := corner_steps[axis_y]
	local_points := make(map[int]light_point, len(lights))
	occupied := make(map[light_point]int, len(lights))
	for light := range lights {
		a, ok_a := origin_steps[light]
		b, ok_b := x_steps[light]
		c, ok_c := y_steps[light]
		if !ok_a || !ok_b || !ok_c {
			return nil, fmt.Errorf("light %d is disconnected from a grid corner", light)
		}

		x_numerator := a - b + side
		y_numerator := a - c + side
		if x_numerator%2 != 0 || y_numerator%2 != 0 {
			return nil, fmt.Errorf("light %d does not map to an integer grid coordinate", light)
		}
		point := light_point{X: x_numerator / 2, Y: y_numerator / 2}
		if point.X < 0 || point.X > side || point.Y < 0 || point.Y > side {
			return nil, fmt.Errorf("light %d maps outside the grid", light)
		}
		if other, exists := occupied[point]; exists {
			return nil, fmt.Errorf("lights %d and %d map to the same grid coordinate", light, other)
		}
		local_points[light] = point
		occupied[point] = light
	}
	if len(lights) != (side+1)*(side+1) {
		return nil, fmt.Errorf("grid has %d lights; expected %d for side length %d", len(lights), (side+1)*(side+1), side)
	}

	anchor_points := map[int]light_point{
		1: {X: 47, Y: 30},
		2: {X: 29, Y: 59},
		3: {X: 56, Y: 35},
	}
	for light := range anchor_points {
		if _, ok := local_points[light]; !ok {
			return nil, fmt.Errorf("anchor light %d is missing", light)
		}
	}

	var result map[int]light_point
	for orientation := 0; orientation < 8; orientation++ {
		local_anchor1 := transform_point(local_points[1], side, orientation)
		offset := light_point{
			X: anchor_points[1].X - local_anchor1.X,
			Y: anchor_points[1].Y - local_anchor1.Y,
		}

		matches := true
		for _, light := range []int{2, 3} {
			point := transform_point(local_points[light], side, orientation)
			point.X += offset.X
			point.Y += offset.Y
			if point != anchor_points[light] {
				matches = false
				break
			}
		}
		if !matches {
			continue
		}
		if result != nil {
			return nil, fmt.Errorf("multiple grid orientations match the anchor lights")
		}

		result = make(map[int]light_point, len(local_points))
		for light, point := range local_points {
			point = transform_point(point, side, orientation)
			point.X += offset.X
			point.Y += offset.Y
			result[light] = point
		}
	}
	if result == nil {
		return nil, fmt.Errorf("no grid orientation matches the anchor lights")
	}
	return result, nil
}

func main() {
	file, err := os.Open("day6/input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	input := make(map[int]map[int]struct{}, 0)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, "-")
		point, _ := strconv.Atoi(parts[0])
		links := strings.SplitSeq(parts[1], ",")
		for l := range links {
			link, _ := strconv.Atoi(l)
			if _, ok := input[point]; !ok {
				input[point] = map[int]struct{}{link: {}}
			} else {
				input[point][link] = struct{}{}
			}

			// now do the other way
			if _, ok := input[link]; !ok {
				input[link] = map[int]struct{}{point: {}}
			} else {
				input[link][point] = struct{}{}
			}
		}
	}
	if err := scanner.Err(); err != nil {
		panic(err)
	}

	var part1 int
	bfs_results := make(map[int]int)

	for light := range input {
		distanced_map := light_bfs(input, light)

		keys := slices.Collect(maps.Keys(*distanced_map))
		slices.SortFunc(keys, func(a, b int) int {
			return cmp.Compare((*distanced_map)[b], (*distanced_map)[a])
		})

		bfs_results[light] = (*distanced_map)[keys[0]]
	}

	// got the longest light distances now; find the smallest overall
	keys := slices.Collect(maps.Keys(bfs_results))
	slices.SortFunc(keys, func(a, b int) int {
		return cmp.Compare(bfs_results[a], bfs_results[b])
	})

	part1 = keys[0]
	println(part1)

	coordinates, err := light_coordinates(input)
	if err != nil {
		panic(err)
	}
	light2026, ok := coordinates[2026]
	if !ok {
		panic("light 2026 is missing")
	}
	fmt.Printf("(%d, %d)", light2026.X, light2026.Y)
}
