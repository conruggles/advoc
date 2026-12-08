package main

import (
	"bufio"
	"fmt"
	"math/big"
	"os"
	"slices"
	"strconv"
	"strings"
)

const SHOVEL = "SHOVEL"
const X = "X"

type point struct {
	x *big.Rat
	y *big.Rat
}

type linearEquation struct {
	terms map[string]int
	x     *big.Rat
	y     *big.Rat
}

type linearRow struct {
	terms map[int]*big.Rat
	x     *big.Rat
	y     *big.Rat
}

func rationalInt(value int) *big.Rat {
	return new(big.Rat).SetInt64(int64(value))
}

func midpoint(a, b *big.Rat) *big.Rat {
	sum := new(big.Rat).Add(a, b)
	return new(big.Rat).Quo(sum, big.NewRat(2, 1))
}

func twiceMinus(a, b *big.Rat) *big.Rat {
	twiceA := new(big.Rat).Mul(a, big.NewRat(2, 1))
	return new(big.Rat).Sub(twiceA, b)
}

func addInt(a *big.Rat, value int) *big.Rat {
	return new(big.Rat).Add(a, rationalInt(value))
}

func subtractInt(a *big.Rat, value int) *big.Rat {
	return new(big.Rat).Sub(a, rationalInt(value))
}

func formatPoint(p point) string {
	if p.x == nil || p.y == nil {
		return "<unknown>"
	}
	return fmt.Sprintf("%s,%s", p.x.RatString(), p.y.RatString())
}

func addTerm(terms map[string]int, name string, coefficient int) {
	terms[name] += coefficient
	if terms[name] == 0 {
		delete(terms, name)
	}
}

func subtractScaledRow(target, source *linearRow, factor *big.Rat) {
	for column, coefficient := range source.terms {
		product := new(big.Rat).Mul(factor, coefficient)
		if current, ok := target.terms[column]; ok {
			next := new(big.Rat).Sub(current, product)
			if next.Sign() == 0 {
				delete(target.terms, column)
			} else {
				target.terms[column] = next
			}
		} else if product.Sign() != 0 {
			target.terms[column] = new(big.Rat).Neg(product)
		}
	}
	target.x = new(big.Rat).Sub(target.x, new(big.Rat).Mul(factor, source.x))
	target.y = new(big.Rat).Sub(target.y, new(big.Rat).Mul(factor, source.y))
}

func solveLinearSystem(anchors map[string]point, instructions map[string][]string) (map[string]point, int, int, error) {
	equations := make([]linearEquation, 0)
	namesSet := make(map[string]struct{})
	for name, p := range anchors {
		namesSet[name] = struct{}{}
		equations = append(equations, linearEquation{
			terms: map[string]int{name: 1},
			x:     p.x,
			y:     p.y,
		})
	}

	for name, rules := range instructions {
		namesSet[name] = struct{}{}
		for _, rule := range rules {
			parts := strings.Fields(rule)
			terms := make(map[string]int)
			var x, y *big.Rat
			if parts[1] == "between" {
				addTerm(terms, name, 2)
				addTerm(terms, parts[2], -1)
				addTerm(terms, parts[4], -1)
				x, y = rationalInt(0), rationalInt(0)
			} else if strings.Contains(parts[1], ",") {
				points := strings.Split(parts[1], ",")
				dx, err := strconv.Atoi(strings.TrimPrefix(points[0], "+"))
				if err != nil {
					return nil, 0, 0, fmt.Errorf("invalid X offset in %q: %w", rule, err)
				}
				dy, err := strconv.Atoi(strings.TrimPrefix(points[1], "+"))
				if err != nil {
					return nil, 0, 0, fmt.Errorf("invalid Y offset in %q: %w", rule, err)
				}
				addTerm(terms, name, 1)
				addTerm(terms, parts[3], -1)
				x, y = rationalInt(dx), rationalInt(dy)
				namesSet[parts[3]] = struct{}{}
			} else {
				return nil, 0, 0, fmt.Errorf("unrecognized instruction %q", rule)
			}
			for pointName := range terms {
				namesSet[pointName] = struct{}{}
			}
			equations = append(equations, linearEquation{terms: terms, x: x, y: y})
		}
	}

	names := make([]string, 0, len(namesSet))
	for name := range namesSet {
		names = append(names, name)
	}
	slices.Sort(names)
	indices := make(map[string]int, len(names))
	for i, name := range names {
		indices[name] = i
	}

	pivots := make(map[int]*linearRow)
	for equationIndex, equation := range equations {
		row := &linearRow{
			terms: make(map[int]*big.Rat, len(equation.terms)),
			x:     new(big.Rat).Set(equation.x),
			y:     new(big.Rat).Set(equation.y),
		}
		for name, coefficient := range equation.terms {
			row.terms[indices[name]] = rationalInt(coefficient)
		}

		for len(row.terms) > 0 {
			pivot := len(names)
			for column := range row.terms {
				if column < pivot {
					pivot = column
				}
			}
			if existing, ok := pivots[pivot]; ok {
				subtractScaledRow(row, existing, row.terms[pivot])
				continue
			}

			pivotValue := new(big.Rat).Set(row.terms[pivot])
			for column, coefficient := range row.terms {
				row.terms[column] = new(big.Rat).Quo(coefficient, pivotValue)
			}
			row.x.Quo(row.x, pivotValue)
			row.y.Quo(row.y, pivotValue)
			pivots[pivot] = row
			break
		}
		if len(row.terms) == 0 && (row.x.Sign() != 0 || row.y.Sign() != 0) {
			return nil, len(names), len(pivots), fmt.Errorf("inconsistent coordinate constraints at equation %d", equationIndex+1)
		}
	}

	pivotColumns := make([]int, 0, len(pivots))
	for column := range pivots {
		pivotColumns = append(pivotColumns, column)
	}
	slices.Sort(pivotColumns)
	for i := len(pivotColumns) - 1; i >= 0; i-- {
		column := pivotColumns[i]
		pivotRow := pivots[column]
		for j := 0; j < i; j++ {
			row := pivots[pivotColumns[j]]
			if factor, ok := row.terms[column]; ok {
				subtractScaledRow(row, pivotRow, factor)
			}
		}
	}

	solved := make(map[string]point)
	for column, name := range names {
		row, ok := pivots[column]
		if !ok {
			continue
		}
		unique := true
		for termColumn := range row.terms {
			if termColumn != column {
				unique = false
				break
			}
		}
		if unique {
			solved[name] = point{
				x: new(big.Rat).Set(row.x),
				y: new(big.Rat).Set(row.y),
			}
		}
	}
	return solved, len(names), len(pivots), nil
}

func main() {
	file, err := os.Open("day7/input.txt")
	if err != nil {
		panic(err)
	}

	defer file.Close()

	instructions := make(map[string][]string)
	coords := make(map[string]point)

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Fields(line)
		if strings.HasPrefix(strings.Join(parts[1:], " "), "is at") {
			points := strings.Split(parts[3], ",")
			x, _ := strconv.Atoi(points[0])
			y, _ := strconv.Atoi(points[1])
			coords[parts[0]] = point{x: rationalInt(x), y: rationalInt(y)}
			continue
		}

		if insts, ok := instructions[parts[0]]; ok {
			instructions[parts[0]] = append(insts, strings.Join(parts[1:], " "))
		} else {
			instructions[parts[0]] = []string{strings.Join(parts[1:], " ")}
		}
	}

	anchors := make(map[string]point, len(coords))
	for name, p := range coords {
		anchors[name] = p
	}
	allInstructions := make(map[string][]string, len(instructions))
	for name, rules := range instructions {
		allInstructions[name] = append([]string(nil), rules...)
	}

	for len(instructions) > 0 {
		progress := false
		for k := range instructions {
			for i := 0; i < len(instructions[k]); {
				solved := false
				instr := instructions[k][i]
				parts := strings.Fields(instr)
				if parts[1] == "between" {
					kCoords, kOk := coords[k]
					p2Coords, p2Ok := coords[parts[2]]
					p4Coords, p4Ok := coords[parts[4]]

					if !kOk && !p2Ok && !p4Ok {
						i++
						continue
					}

					if !kOk && p2Ok && p4Ok {
						coords[k] = point{
							x: midpoint(p2Coords.x, p4Coords.x),
							y: midpoint(p2Coords.y, p4Coords.y),
						}
						solved = true
					} else if kOk && !p2Ok && p4Ok {
						coords[parts[2]] = point{
							x: twiceMinus(kCoords.x, p4Coords.x),
							y: twiceMinus(kCoords.y, p4Coords.y),
						}
						solved = true
					} else if kOk && p2Ok && !p4Ok {
						coords[parts[4]] = point{
							x: twiceMinus(kCoords.x, p2Coords.x),
							y: twiceMinus(kCoords.y, p2Coords.y),
						}
						solved = true
					} else if kOk && p2Ok && p4Ok {
						if midpoint(p2Coords.x, p4Coords.x).Cmp(kCoords.x) != 0 ||
							midpoint(p2Coords.y, p4Coords.y).Cmp(kCoords.y) != 0 {
							panic(fmt.Sprintf("%s is not between %s and %s", k, parts[2], parts[4]))
						}
						solved = true
					}
				} else if strings.Contains(parts[1], ",") {
					kCoords, kOk := coords[k]
					fromCoords, fromOk := coords[parts[3]]

					if !kOk && !fromOk {
						// we don't have either one; continue
						i++
						continue
					}

					points := strings.Split(parts[1], ",")
					x, _ := strconv.Atoi(strings.TrimPrefix(points[0], "+"))
					y, _ := strconv.Atoi(strings.TrimPrefix(points[1], "+"))
					if !kOk && fromOk {
						// need to work forward
						solved = true
						coords[k] = point{
							x: addInt(fromCoords.x, x),
							y: addInt(fromCoords.y, y),
						}
					} else if kOk && !fromOk {
						// need to work backward
						solved = true
						coords[parts[3]] = point{
							x: subtractInt(kCoords.x, x),
							y: subtractInt(kCoords.y, y),
						}
					} else if kOk && fromOk {
						if addInt(fromCoords.x, x).Cmp(kCoords.x) != 0 ||
							addInt(fromCoords.y, y).Cmp(kCoords.y) != 0 {
							panic(fmt.Sprintf("%s has inconsistent offset from %s", k, parts[3]))
						}
						solved = true
					}
				} else {
					panic("wtf? " + parts[1])
				}

				if !solved {
					i++
					continue
				}

				progress = true
				instructions[k] = slices.Delete(instructions[k], i, i+1)

				if len(instructions[k]) == 0 {
					delete(instructions, k)
				}
			}
		}

		totalInst := 0
		for _, k := range instructions {
			totalInst += len(k)
		}
		fmt.Printf("found %d, still %d to go with %d instructions\n", len(coords), len(instructions), totalInst)

		if !progress {
			fmt.Println("Local propagation stalled; solving all constraints as a linear system.")
			solved, variableCount, rank, err := solveLinearSystem(anchors, allInstructions)
			if err != nil {
				panic(err)
			}
			coords = solved
			fmt.Printf("linear system: %d variables, rank %d, %d uniquely determined points\n",
				variableCount, rank, len(coords))
			if _, ok := coords[X]; !ok {
				fmt.Println("X remains underdetermined; unresolved clues:")
				for k, rules := range allInstructions {
					for _, rule := range rules {
						fmt.Printf("  %s: %q\n", k, rule)
					}
				}
			}
			break
		}
	}

	if point, ok := coords[SHOVEL]; ok {
		fmt.Printf("part1: %s\n", formatPoint(point))
	} else {
		fmt.Printf("part1: unable to resolve %s\n", SHOVEL)
	}
	if point, ok := coords[X]; ok {
		fmt.Printf("part2: %s\n", formatPoint(point))
	} else {
		fmt.Printf("part2: unable to resolve %s\n", X)
	}
}
