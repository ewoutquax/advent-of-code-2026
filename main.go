package main

import (
	_ "aoc-2026/day01-dusty-shed"
	"path"

	"aoc-2026/pkg/runner"
	"path/filepath"

	"fmt"
	"os"
	"slices"
	"strings"
)

func main() {
	if len(os.Args) == 2 && slices.Contains(runner.AvailableDays(), os.Args[1]) {
		execPuzzle(os.Args[1])
	} else {
		printPuzzleNumbers()
	}
}

func execPuzzle(day string) {
	inputFile := fmt.Sprintf("day%s.txt", day)
	fullFilePath, _ := filepath.Abs(path.Join(".", "inputs", inputFile))

	fnSolver := runner.Solvers()[day]

	fnSolver(fullFilePath)
}

func printPuzzleNumbers() {
	fmt.Printf("Choose an available puzzle:\n%v\n\n", strings.Join(runner.AvailableDays(), ", "))
}
