package main

import (
	"bufio"
	"cmp"
	"fmt"
	"maps"
	"os"
	"slices"
	"strconv"
)

func main() {
	file, err := os.Open("day1/input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	inputVals := make([]string, 0)
	nums := make(map[string]int, 0)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		inputVals = append(inputVals, line)
	}

	for _, v := range inputVals {
		nums[v]++
	}

	keys := slices.Collect(maps.Keys(nums))
	slices.SortFunc(keys, func(a, b string) int {
		return cmp.Compare(nums[b], nums[a])
	})
	part1 := 1
	for i := range 3 {
		num, _ := strconv.Atoi(keys[i])
		fmt.Println(keys[i], num)
		part1 *= num
	}

	part2 := 1
	for j := len(keys) - 3; j < len(keys); j++ {
		num, _ := strconv.Atoi(keys[j])
		fmt.Println(keys[j], num)
		part2 *= num
	}
	fmt.Println("part1: ", part1)
	fmt.Println("part2: ", part2)
}
