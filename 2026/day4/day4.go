package main

import (
	"bufio"
	"os"
	"strings"
)

func getInstCnt(inst string) int {
	for length := 1; length <= len(inst); length++ {
		pattern := make([]byte, length)
		for i := range pattern {
			pattern[i] = '?'
		}

		valid := true
		for i := 0; i < len(inst); i++ {
			color := inst[i]
			if color == '?' {
				continue
			}

			slot := i % length
			if pattern[slot] != '?' && pattern[slot] != color {
				valid = false
				break
			}
			pattern[slot] = color
		}

		if valid {
			return length
		}
	}
	return len(inst)
}

func main() {
	file, err := os.Open("day4/input.txt")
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
	for i := range input {
		part1 += getInstCnt(input[i])
	}

	var part2 int
	p2Inst := strings.Join(input, "")
	part2 = getInstCnt(p2Inst)

	println(part1)
	println(part2)
}
