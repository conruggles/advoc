package main

import (
	"os"
	"strconv"
	"strings"
)

type ButtonType int

const (
	Number ButtonType = iota
	Multiply
	Divide
	Replace
	Octal
	Delete
)

func TranslateButtonType(s string) ButtonType {
	if strings.Contains(s, "->") {
		return Replace
	} else if strings.Contains(s, "*") {
		return Multiply
	} else if strings.Contains(s, "/") {
		return Divide
	} else if len(s) == 1 {
		return Number
	} else if strings.Contains(s, "oct") {
		return Octal
	} else {
		return Delete
	}
}

type BaseButton interface {
	PerformOp(input string) string
	GetType() ButtonType
}

type Button struct {
	Type ButtonType
}

func (b Button) GetType() ButtonType {
	return b.Type
}

type NumberButton struct {
	Button
	Value int
}

func (b NumberButton) PerformOp(input string) string {
	if input == "0" {
		return string(b.Value)
	}
	return input + string(b.Value)
}

type MultiplyButton struct {
	Button
	Factor int
}

func (b MultiplyButton) PerformOp(input string) string {
	num, _ := strconv.Atoi(input)
	return strconv.Itoa(num * b.Factor)
}

type DivideButton struct {
	Button
	Divisor int
}

func (b DivideButton) PerformOp(input string) string {
	num, _ := strconv.Atoi(input)
	return strconv.Itoa(num / b.Divisor)
}

type ReplaceButton struct {
	Button
	Old string
	New string
}

func (b ReplaceButton) PerformOp(input string) string {
	return strings.ReplaceAll(input, b.Old, b.New)
}

type OctalButton struct {
	Button
}

func (b OctalButton) PerformOp(input string) string {
	num, _ := strconv.ParseInt(input, 10, 64)
	return strconv.FormatInt(num, 8)
}

type DeleteButton struct {
	Button
}

func (b DeleteButton) PerformOp(input string) string {
	s := input[:len(input)-1]
	if len(s) == 0 {
		return "0"
	}
	return s
}

func main() {
	file, err := os.ReadFile("day5/input.txt")
	if err != nil {
		panic(err)
	}

	buttonDefs := strings.Fields(string(file))

	buttons := make(map[string]BaseButton, len(buttonDefs))
	for _, def := range buttonDefs {
		def = strings.Trim(def, "[]")
		switch TranslateButtonType(def) {
		case Number:
			buttons[def] = NumberButton{Value: int(def[0])}
		case Multiply:
			factor, _ := strconv.Atoi(strings.TrimPrefix(def, "*"))
			buttons[def] = MultiplyButton{Factor: factor}
		case Divide:
			divisor, _ := strconv.Atoi(strings.TrimPrefix(def, "/"))
			buttons[def] = DivideButton{Divisor: divisor}
		case Replace:
			parts := strings.Split(def, "->")
			buttons[def] = ReplaceButton{Old: parts[0], New: parts[1]}
		case Octal:
			buttons[def] = OctalButton{}
		case Delete:
			buttons[def] = DeleteButton{}
		}
	}

	part1Sets := make(map[int]struct{})
	for key := range buttons {
		keyNum := "0"
		keyNum = buttons[key].PerformOp(keyNum)
		numInt, _ := strconv.Atoi(keyNum)
		part1Sets[numInt] = struct{}{}
		for key2 := range buttons {
			key2Num := buttons[key2].PerformOp(keyNum)
			numInt, _ := strconv.Atoi(key2Num)
			part1Sets[numInt] = struct{}{}
			for key3 := range buttons {
				key3Num := buttons[key3].PerformOp(key2Num)
				numInt, _ := strconv.Atoi(key3Num)
				part1Sets[numInt] = struct{}{}
			}
		}
	}

	var part1 int
	for v := range part1Sets {
		part1 += v
	}

	println(part1)

	seen := map[string]bool{"0": true}
	queue := []string{"0"}

	for i := 0; i < len(queue); i++ {
		curr := queue[i]
		for _, button := range buttons {
			test := button.PerformOp(curr)
			if len(test) > 4 || seen[test] {
				continue
			}

			seen[test] = true
			queue = append(queue, test)
		}
	}

	var part2 int
	for v := range seen {
		val, _ := strconv.Atoi(v)
		part2 += val
	}

	println(part2)
}
