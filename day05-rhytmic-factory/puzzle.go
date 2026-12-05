package day05rhytmicfactory

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ewoutquax/advent-of-code-2026/pkg/runner"
	"github.com/ewoutquax/advent-of-code-2026/pkg/utils"
)

const Day string = "05"

type Instruction func(int) int

func SumAllReachableNumbers(instructions []Instruction) int {
	allReachableNumbers := make(map[int]struct{})

	allNumbersReachableFrom(0, instructions, allReachableNumbers)

	var sum int = 0
	for nr := range allReachableNumbers {
		sum += nr
	}

	return sum
}

func allNumbersReachableFrom(startNr int, instructions []Instruction, allReachableNumbers map[int]struct{}) {
	for _, fnInstruction := range instructions {
		newNr := fnInstruction(startNr)

		if newNr < 10000 {
			if _, ok := allReachableNumbers[newNr]; !ok {
				allReachableNumbers[newNr] = struct{}{}
				allNumbersReachableFrom(newNr, instructions, allReachableNumbers)
			}
		}
	}
}

func SumReachableNumbers(instructions []Instruction) int {
	var sum int = 0

	for _, number := range FindReachableNumbers(instructions) {
		sum += number
	}

	return sum
}

func FindReachableNumbers(instructions []Instruction) []int {
	var reachableNumbers map[int]struct{} = make(map[int]struct{})

	startNr := 0
	for _, fnButton1 := range instructions {
		nrButton1 := fnButton1(startNr)
		reachableNumbers[nrButton1] = struct{}{}

		for _, fnButton2 := range instructions {
			nrButton2 := fnButton2(nrButton1)
			reachableNumbers[nrButton2] = struct{}{}

			for _, fnButton3 := range instructions {
				nrButton3 := fnButton3(nrButton2)

				reachableNumbers[nrButton3] = struct{}{}
			}
		}
	}

	var ints []int = make([]int, 0, len(reachableNumbers))
	for nr := range reachableNumbers {
		ints = append(ints, nr)
	}

	return ints
}

func ParseInput(line string) []Instruction {
	parts := strings.Split(line, " ")

	var instructions []Instruction = make([]Instruction, len(parts))

	for idx, part := range parts {
		instructions[idx] = parsePart(part)
	}

	return instructions
}

func parsePart(part string) Instruction {
	stripped := part[1 : len(part)-1]

	switch {
	case strings.HasPrefix(stripped, "*"):
		return parseMultiply(stripped)
	case strings.HasPrefix(stripped, "/"):
		return parseDivide(stripped)
	case strings.Contains(stripped, "->"):
		return parseReplace(stripped)
	case stripped == "oct":
		return parseOctal(stripped)
	case stripped == "bksp":
		return parseBackspace(stripped)
	default:
		return parseAppend(stripped)
	}
}

func parseBackspace(string) Instruction {
	return func(value int) int {
		return value / 10
	}
}

func parseOctal(string) Instruction {
	return func(value int) int {
		text := strconv.FormatInt(int64(value), 8)
		return convAtoI(text)
	}
}

func parseReplace(stripped string) Instruction {
	parts := strings.Split(stripped, "->")
	from := parts[0]
	to := parts[1]

	return func(value int) int {
		text := fmt.Sprintf("%d", value)
		newText := strings.ReplaceAll(text, from, to)

		return convAtoI(newText)
	}
}

func parseDivide(stripped string) Instruction {
	operator := convAtoI(stripped[1:])

	return func(value int) int { return value / operator }
}

func parseMultiply(stripped string) Instruction {
	operator := convAtoI(stripped[1:])

	return func(value int) int { return value * operator }
}

func parseAppend(stripped string) Instruction {
	operator := convAtoI(stripped)

	return func(value int) int { return value*10 + operator }
}

func convAtoI(stripped string) int {
	nr, err := strconv.Atoi(stripped)
	if err != nil {
		panic(err)
	}
	return nr
}

func solve(filePath string) {
	line := utils.ReadFileAsLine(filePath)
	instructions := ParseInput(line)

	fmt.Printf("SumReachableNumbers(instructions): %v\n", SumReachableNumbers(instructions))
	fmt.Printf("SumAllReachableNumbers(instructions): %v\n", SumAllReachableNumbers(instructions))
}

func init() {
	runner.Register(Day, solve)
}
