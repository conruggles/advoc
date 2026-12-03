package main

import (
	"container/heap"
	"fmt"
	"os"
	"strings"
)

const pattern = "roygbv"

func findDistance(curPos string, target string) int {
	pos := strings.Index(pattern, curPos)
	ind := strings.Index(pattern, target)
	if ind > pos {
		return ind - pos
	} else if ind < pos {
		return len(pattern) - pos + ind
	} else {
		return len(pattern)
	}
}

type StringHeap struct {
	items     []string
	curLetter string
}

func NewStringHeap() *StringHeap {
	return &StringHeap{}
}

func (h StringHeap) Len() int { return len(h.items) }
func (h StringHeap) Less(i, j int) bool {
	return findDistance(h.curLetter, h.items[i]) > findDistance(h.curLetter, h.items[j])
}
func (h StringHeap) Swap(i, j int) { h.items[i], h.items[j] = h.items[j], h.items[i] }
func (h *StringHeap) Push(x interface{}) {
	h.items = append(h.items, x.(string))
}
func (h *StringHeap) Pop() interface{} {
	old := h.items
	n := len(old)
	x := old[n-1]
	h.items = old[0 : n-1]
	h.curLetter = x
	return x
}

func main() {
	file, err := os.ReadFile("day2/input.txt")
	if err != nil {
		panic(err)
	}

	input := string(file)

	var pos int
	var part1 int
	for i := 0; i < len(input); i++ {
		next := string(input[i])
		dist := findDistance(string(pattern[pos]), next)
		part1 += dist
		pos = strings.Index(pattern, next)
	}
	fmt.Println("part1: ", part1)

	var part2 int
	inputHeap := NewStringHeap()
	pos = 0
	inputHeap.curLetter = string(pattern[pos])
	heap.Init(inputHeap)
	for i := 0; i < len(input); i++ {
		next := string(input[i])
		heap.Push(inputHeap, next)
	}

	for inputHeap.Len() > 0 {
		next := heap.Pop(inputHeap).(string)
		dist := findDistance(string(pattern[pos]), next)
		part2 += dist
		pos = strings.Index(pattern, next)
	}
	fmt.Println("part2: ", part2)
}
