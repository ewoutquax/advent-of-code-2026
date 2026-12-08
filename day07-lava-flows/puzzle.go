package day07lavaflows

import (
	"fmt"
	"image"
	"slices"
	"strconv"
	"strings"

	"github.com/ewoutquax/advent-of-code-2026/pkg/runner"
	"github.com/ewoutquax/advent-of-code-2026/pkg/utils"
)

type Location struct {
	IsKnown    bool
	Name       string
	Coordinate image.Point
	Lines      []string
}

const Day string = "07"

var inCalculation map[string]struct{} = make(map[string]struct{})

func (l *Location) GetCoordinate(locations map[string]*Location) (image.Point, error) {
	fmt.Printf("[GetCoordinate] %v\n", l.Name)
	var line string

	if !l.IsKnown {
		if _, ok := inCalculation[l.Name]; ok {
			// fmt.Printf("[GetCoordinate] %v: already inCalculation\n", l.Name)
			return image.Point{}, fmt.Errorf("%s is already inCalculation", l.Name)
		}
		inCalculation[l.Name] = struct{}{}

		for idx := 0; idx < len(l.Lines) && !l.IsKnown; idx++ {
			line = l.Lines[idx]

			solveUnknownInLine(line, l, locations)
		}

		delete(inCalculation, l.Name)
		if !l.IsKnown {
			return image.Point{}, fmt.Errorf("%s in not calculatable", l.Name)
		}
	}

	return l.Coordinate, nil
}

func solveUnknownInLine(line string, l *Location, locations map[string]*Location) {
	// fmt.Printf("%s: line (%d/%d): %v\n", l.Name, idx+1, len(l.Lines), line)

	var coor image.Point
	var err error = fmt.Errorf("No suitable line found for %s", l.Name)

	parts := strings.Split(line, " ")
	switch {
	case strings.Contains(line, "is at"):
		coordinates := strings.Split(parts[len(parts)-1], ",")
		coor = image.Pt(
			convAtoI(coordinates[0]),
			convAtoI(coordinates[1]),
		)
		err = nil
	case strings.Contains(line, "from"):
		offsets := strings.Split(parts[2], ",")

		names := getNamesFromLine(line)
		idxMyName := slices.Index(names, l.Name)

		if idxMyName == 0 {
			relative := locations[names[1]]
			coor, err = relative.GetCoordinate(locations)
			if err == nil {
				coor = coor.Add(image.Pt(
					convAtoI(offsets[0]),
					convAtoI(offsets[1]),
				))
			}
		}
		if idxMyName == 1 {
			relative := locations[names[0]]
			coor, err = relative.GetCoordinate(locations)
			if err == nil {
				coor = coor.Add(image.Pt(
					convAtoI(offsets[0])*-1,
					convAtoI(offsets[1])*-1,
				))
			}
		}
	case strings.Contains(line, "between"):
		names := getNamesFromLine(line)
		idxMyName := slices.Index(names, l.Name)

		if idxMyName == 0 {
			relativeName1 := names[1]
			relativeName2 := names[2]
			relative1 := locations[relativeName1]
			relative2 := locations[relativeName2]

			coordinate1, err1 := relative1.GetCoordinate(locations)
			coordinate2, err2 := relative2.GetCoordinate(locations)

			err = nil
			if err1 != nil {
				err = err1
			} else if err2 != nil {
				err = err2
			}

			if err == nil {
				coor = image.Pt(
					(coordinate1.X+coordinate2.X)/2,
					(coordinate1.Y+coordinate2.Y)/2,
				)
			}
		}
		if idxMyName == 1 {
			relativeName1 := names[0]
			relativeName2 := names[2]
			relative1 := locations[relativeName1]
			relative2 := locations[relativeName2]

			coordinate1, err1 := relative1.GetCoordinate(locations)
			coordinate2, err2 := relative2.GetCoordinate(locations)

			err = nil
			if err1 != nil {
				err = err1
			} else if err2 != nil {
				err = err2
			}

			if err == nil {
				coor = image.Pt(
					(coordinate1.X*2 - coordinate2.X),
					(coordinate1.Y*2 - coordinate2.Y),
				)
			}
		}
		if idxMyName == 2 {
			relativeName1 := names[0]
			relativeName2 := names[1]
			relative1 := locations[relativeName1]
			relative2 := locations[relativeName2]

			coordinate1, err1 := relative1.GetCoordinate(locations)
			coordinate2, err2 := relative2.GetCoordinate(locations)

			err = nil
			if err1 != nil {
				err = err1
			} else if err2 != nil {
				err = err2
			}

			if err == nil {
				coor = image.Pt(
					(coordinate1.X*2 - coordinate2.X),
					(coordinate1.Y*2 - coordinate2.Y),
				)
			}
		}
	default:
		panic("No valid case found")
	}

	if err == nil {
		l.Coordinate = coor
		l.IsKnown = true
		fmt.Printf("%v is at %s via line '%s'\n", l.Name, l.Coordinate.String(), line)
	} else {
		panic(err)
	}
}

func convAtoI(s string) int {
	nr, err := strconv.Atoi(s)
	if err != nil {
		panic(err)
	}
	return nr
}

func ParseInput(lines []string) map[string]*Location {
	var locations map[string]*Location = make(map[string]*Location, len(lines))

	for _, line := range lines {
		locationNames := getNamesFromLine(line)

		for _, locationName := range locationNames {
			if _, ok := locations[locationName]; !ok {
				locations[locationName] = &Location{
					IsKnown:    false,
					Name:       locationName,
					Coordinate: image.Point{},
					Lines:      make([]string, 0),
				}
			}

			locations[locationName].Lines = append(locations[locationName].Lines, line)
		}
	}

	return locations
}

func getNamesFromLine(line string) []string {
	parts := strings.Split(line, " ")
	switch {
	case strings.Contains(line, "at"):
		return []string{parts[0]}
	case strings.Contains(line, "from"):
		return []string{parts[0], parts[len(parts)-1]}
	case strings.Contains(line, "between"):
		return []string{parts[0], parts[len(parts)-3], parts[len(parts)-1]}
	default:
		panic(fmt.Sprintf("Unrecognized line: '%s'", line))
	}
}

func GetCoordinate(name string, locations map[string]*Location) image.Point {
	loc, err := locations[name].GetCoordinate(locations)
	if err != nil {
		panic(err)
	}

	return loc
}

func FindAllLocation(lines []string, locations map[string]*Location) {
	for !locations["X"].IsKnown {
		for _, line := range lines {
			// fmt.Printf("testing line: %v\n", line)
			locationNames := getNamesFromLine(line)
			switch {
			case strings.Contains(line, "is at"):
				if !locations[locationNames[0]].IsKnown {
					solveUnknownInLine(line, locations[locationNames[0]], locations)
				}
			case strings.Contains(line, "from"):
				if locations[locationNames[0]].IsKnown && !locations[locationNames[1]].IsKnown {
					solveUnknownInLine(line, locations[locationNames[1]], locations)
				} else if !locations[locationNames[0]].IsKnown && locations[locationNames[1]].IsKnown {
					solveUnknownInLine(line, locations[locationNames[0]], locations)
				}
			case strings.Contains(line, "between"):
				if locations[locationNames[0]].IsKnown && locations[locationNames[1]].IsKnown && !locations[locationNames[2]].IsKnown {
					solveUnknownInLine(line, locations[locationNames[2]], locations)
				} else if locations[locationNames[0]].IsKnown && !locations[locationNames[1]].IsKnown && locations[locationNames[2]].IsKnown {
					solveUnknownInLine(line, locations[locationNames[1]], locations)
				} else if !locations[locationNames[0]].IsKnown && locations[locationNames[1]].IsKnown && locations[locationNames[2]].IsKnown {
					solveUnknownInLine(line, locations[locationNames[0]], locations)
				}
			default:
				panic("No valid case found")
			}
		}
	}
}

func solve(filePath string) {
	lines := utils.ReadFileAsLines(filePath)
	locations := ParseInput(lines)
	FindAllLocation(lines, locations)

	// fmt.Printf("locations[\"SHOVEL\"].GetCoordinate(locations): %v\n", GetCoordinate("SHOVEL", locations))
	fmt.Printf("locations[\"X\"].GetCoordinate(locations): %v\n", GetCoordinate("X", locations))
}

func init() {
	runner.Register(Day, solve)
}
