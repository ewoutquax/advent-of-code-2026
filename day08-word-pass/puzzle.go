package day08wordpass

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/ewoutquax/advent-of-code-2026/pkg/runner"
	"github.com/ewoutquax/advent-of-code-2026/pkg/utils"
)

type MetaData struct {
	Seed   string
	Start  int
	Length int
}

const Day string = "08"

func FindPassword(m MetaData) string {
	// updatedStart := uint64(m.Start) + 100000000000000
	updatedStart := uint64(m.Start)
	targetEnd := updatedStart + uint64(m.Length)
	currentLength := uint64(len(m.Seed))
	increase := uint64(0)
	for uint64(currentLength) < targetEnd {
		increase++
		currentLength += increase
	}

	prevLength := currentLength - increase

	fmt.Printf("targetEnd %d was reached at increase %d, giving length: %v\n", targetEnd, increase, currentLength)
	fmt.Printf("One iteration earlier, the password had length: %d\n", prevLength)
	fmt.Printf("Meaning that the password originated from the chunk (%d - %d)\n", increase+1, increase*2)
	fmt.Printf("But those %d chars have been reversed\n", increase)
	fmt.Printf("The target chunk is %d after the previous end\n", updatedStart-prevLength)
	fmt.Printf("So the originating chunk is from %d - %d\n", 1+increase+increase-updatedStart+prevLength-uint64(m.Length), increase+increase-updatedStart+prevLength)

	password := m.Seed

	n := 0
	for len(password) < m.Start+m.Length {
		n++

		subSeed := password[n-1 : n+n-1]
		for idx := len(subSeed) - 1; idx >= 0; idx-- {
			password += string(subSeed[idx])
		}
	}

	fmt.Printf("password: %v\n", password)

	return password[m.Start-1 : m.Start+m.Length-1]
}

func ParseInput(lines []string) MetaData {
	var metaData MetaData = MetaData{}

	for idx, line := range lines {
		parts := strings.Split(line, ": ")

		switch idx {
		case 0:
			metaData.Seed = parts[1]
		case 1:
			metaData.Start = convAtoI(parts[1])
		case 2:
			metaData.Length = convAtoI(parts[1])
		default:
			panic("No valid case found")
		}
	}

	return metaData
}

func convAtoI(s string) int {
	nr, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return nr
}

func solve(filePath string) {
	lines := utils.ReadFileAsLines(filePath)
	metaData := ParseInput(lines)

	fmt.Printf("FindPassword(metaData): %v\n", FindPassword(metaData))
}

func init() {
	runner.Register(Day, solve)
}
