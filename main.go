package main

import (
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	_ "github.com/ewoutquax/advent-of-code-2026/day01-dusty-shed"
	_ "github.com/ewoutquax/advent-of-code-2026/day02-fulminating-farmland"
	_ "github.com/ewoutquax/advent-of-code-2026/day03-foggy-forest"
	_ "github.com/ewoutquax/advent-of-code-2026/day04-perilous-pier"
	_ "github.com/ewoutquax/advent-of-code-2026/day05-rhytmic-factory"
	_ "github.com/ewoutquax/advent-of-code-2026/day06-obscured-airfield"
	_ "github.com/ewoutquax/advent-of-code-2026/day07-lava-flows"
	_ "github.com/ewoutquax/advent-of-code-2026/day08-word-pass"
	_ "github.com/ewoutquax/advent-of-code-2026/day09-peaceful-parlor"
	_ "github.com/ewoutquax/advent-of-code-2026/day10-icy-expanse"
	"github.com/ewoutquax/advent-of-code-2026/pkg/runner"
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

	startedAt := time.Now()
	fnSolver(fullFilePath)
	endedAt := time.Now()

	duration := endedAt.Sub(startedAt)
	fmt.Printf("-=* Duration of puzzle %s: %v *=-\n", day, duration)
}

func printPuzzleNumbers() {
	fmt.Printf("Choose an available puzzle:\n%v\n\n", strings.Join(runner.AvailableDays(), ", "))
}
