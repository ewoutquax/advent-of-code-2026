package main

import (
	day01 "aoc-2026/day01-dusty-shed"
	"fmt"
	"os"
	"slices"
	"sort"
	"strings"
)

type Solves map[string]func(string)

func main() {
	if len(os.Args) == 2 && slices.Contains(availablePuzzles(), os.Args[1]) {
		execPuzzle(os.Args[1])
	} else {
		printPuzzleNumbers()
	}
}

func execPuzzle(puzzle string) {
	filePath := fmt.Sprintf("./inputs/day%s.txt", puzzle)

	fnPuzzle := solves()[puzzle]

	fnPuzzle(filePath)
}

func solvePuzzle01(filePath string) {
	lines := readFileAsLines(filePath)

	mostCommontIds := day01.MostCommonIds(lines)
	leastCommontIds := day01.LeastCommonIds(lines)
	fmt.Printf("day01.Multiple(mostCommontIds): %v\n", day01.Product(mostCommontIds))
	fmt.Printf("day01.Multiple(leastCommontIds): %v\n", day01.Product(leastCommontIds))
}

func solves() Solves {
	return Solves{
		"01": solvePuzzle01,
	}
}

func printPuzzleNumbers() {
	fmt.Printf("Choose an available puzzle:\n%v\n\n", strings.Join(availablePuzzles(), ", "))
}

func availablePuzzles() (puzzles []string) {
	puzzles = make([]string, 0)
	for puzzle := range solves() {
		puzzles = append(puzzles, puzzle)
	}

	sort.Strings(puzzles)

	return
}

func readFileAsLine(filePath string) string {
	bytes, err := os.ReadFile(filePath)
	if err != nil {
		panic(err)
	}
	return strings.Trim(string(bytes), "\n)")
}

func readFileAsLines(filePath string) []string {
	bytes, err := os.ReadFile(filePath)
	if err != nil {
		panic(err)
	}
	raw := strings.Trim(string(bytes), "\n")

	return strings.Split(raw, "\n")
}

func readFileAsBlocks(filePath string) [][]string {
	bytes, err := os.ReadFile(filePath)
	if err != nil {
		panic(err)
	}

	raw := strings.Trim(string(bytes), "\n")

	parts := strings.Split(raw, "\n\n")

	var blocks [][]string = make([][]string, len(parts))

	for idx, part := range parts {
		blocks[idx] = strings.Split(part, "\n")
	}

	return blocks
}
