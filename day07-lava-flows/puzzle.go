package day07lavaflows

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/ewoutquax/advent-of-code-2026/pkg/runner"
	"github.com/ewoutquax/advent-of-code-2026/pkg/utils"
)

const Day string = "07"

type (
	Row  map[string]float64
	Rows []Row
)

func (r Row) FindPivots() []string {
	var pivots []string = make([]string, 0)

	for key, value := range r {
		if !(key == "x" || key == "y" || value == 0) {
			pivots = append(pivots, key)
			return pivots
		}
	}

	return []string{}
}

func FindLocFor(name string, rows []Row) string {
	var foundRow Row
	for _, row := range rows {
		if value, ok := row[name]; ok && value != 0 {
			foundRow = row
			break
		}
	}

	return fmt.Sprintf("%d,%d", int(math.Round(foundRow["x"]/foundRow[name])), int(math.Round(foundRow["y"]/foundRow[name])))
}

func EliminateVars(rows []Row) {
	for idx1, row1 := range rows {
		for _, pivot := range row1.FindPivots() {
			for idx2, row2 := range rows {
				if dividing := row2[pivot] / row1[pivot]; idx1 != idx2 && dividing != 0 {
					for k, v := range row1 {
						row2[k] -= dividing * v
					}
				}
			}
		}
	}
}

func ParseInput(lines []string) []Row {
	var rows []Row = make([]Row, len(lines))

	for idx, line := range lines {
		rows[idx] = parseLine(line)
	}

	return rows
}

func parseLine(line string) Row {
	parts := strings.Split(line, " ")

	switch {
	case parts[2] == "at":
		return parseLineAt(parts)
	case parts[2] == "between":
		return parseLineBetween(parts)
	case parts[3] == "from":
		return parseLineFrom(parts)
	default:
		panic(fmt.Sprintf("Unknown line type: '%s'", line))
	}
}

func parseLineFrom(parts []string) Row {
	locParts := strings.Split(parts[2], ",")

	return Row{
		parts[0]: 1,
		parts[4]: -1,
		"x":      convAtoFloat(locParts[0]),
		"y":      convAtoFloat(locParts[1]),
	}
}

func parseLineBetween(parts []string) Row {
	return Row{
		parts[0]: 1,
		parts[3]: -0.5,
		parts[5]: -0.5,
		"x":      0,
		"y":      0,
	}
}

func parseLineAt(parts []string) Row {
	locParts := strings.Split(parts[3], ",")

	return Row{
		parts[0]: 1,
		"x":      convAtoFloat(locParts[0]),
		"y":      convAtoFloat(locParts[1]),
	}
}

func convAtoFloat(s string) float64 {
	nr, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}

	return float64(nr)
}

func solve(filePath string) {
	lines := utils.ReadFileAsLines(filePath)
	rows := ParseInput(lines)
	EliminateVars(rows)

	fmt.Printf("FindLocFor(\"SHOVEL\", rows): %v\n", FindLocFor("SHOVEL", rows))
	fmt.Printf("FindLocFor(\"X\", rows): %v\n", FindLocFor("X", rows))
}

func init() {
	runner.Register(Day, solve)
}
