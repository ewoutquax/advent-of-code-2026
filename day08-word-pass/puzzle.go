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
	var wordpass strings.Builder

	var charOffset uint64
	for charOffset = range uint64(m.Length) {
		updatedStart := uint64(m.Start) + charOffset

		for updatedStart > uint64(len(m.Seed)) {
			targetEnd := updatedStart
			currentLength := uint64(len(m.Seed))
			increase := uint64(0)
			for uint64(currentLength) < targetEnd {
				increase++
				currentLength += increase
			}

			prevLength := currentLength - increase

			// fmt.Printf("targetEnd %d was reached at increase %d, giving length: %v\n", targetEnd, increase, currentLength)
			// fmt.Printf("One iteration earlier, the password had length: %d\n", prevLength)
			// fmt.Printf("Meaning that the password originated from the chunk (%d - %d)\n", increase, increase*2-1)
			// fmt.Printf("The target character is %d after the previous end, which we need to reverse in the chunk\n", targetEnd-prevLength)
			// fmt.Printf("So the originating character is from %d\n", increase+increase-targetEnd+prevLength)

			updatedStart = increase + increase - targetEnd + prevLength
		}

		wordpass.WriteString(m.Seed[updatedStart-1 : updatedStart])
	}

	return wordpass.String()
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
	metaDataPart2 := MetaData{
		Seed:   metaData.Seed,
		Start:  metaData.Start + 100000000000000,
		Length: metaData.Length,
	}

	fmt.Printf("FindPassword(metaData): %v\n", FindPassword(metaData))
	fmt.Printf("FindPassword(metaDataPart2): %v\n", FindPassword(metaDataPart2))
}

func init() {
	runner.Register(Day, solve)
}
