package day09peacefulparlor

import (
	"fmt"
	"image"
	"strings"

	"github.com/ewoutquax/advent-of-code-2026/pkg/runner"
	"github.com/ewoutquax/advent-of-code-2026/pkg/utils"
)

type (
	Direction  uint
	Connection struct {
		IsOpen bool
		IsUsed bool
		Tile   *Tile
	}
	Tile struct {
		Location      image.Point
		Char          string
		IsObstruction bool
		IsDamaged     bool
		Connections   map[Direction]Connection
	}
	Mainboard struct {
		MaxX  int
		MaxY  int
		Tiles map[image.Point]*Tile
	}
)

const (
	DirectionUp    Direction = 1
	DirectionRight Direction = 2
	DirectionDown  Direction = 4
	DirectionLeft  Direction = 8
)

const Day string = "09"

var vectors = map[Direction]image.Point{
	DirectionUp:    image.Pt(0, -1),
	DirectionRight: image.Pt(1, 0),
	DirectionDown:  image.Pt(0, 1),
	DirectionLeft:  image.Pt(-1, 0),
}

func (m Mainboard) PrintTimeMs() int {
	var sum int = 0
	for y := range m.MaxY + 1 {
		for x := range m.MaxX + 1 {
			t := printTimeChar(m.Tiles[image.Pt(x, y)].Char) * (1 + y + x*1000)
			fmt.Printf("%d,%d: %v\n", x, y, t)
			sum += t
		}
	}

	return sum
}

func printTimeChar(char string) int {
	return map[string]int{
		"|": 2,
		"-": 3,
		"F": 5,
		"7": 7,
		"L": 11,
		"J": 13,
		".": 0,
		"#": 0,
	}[char]
}

func (t Tile) IsKnown() bool { return t.Char != "." }
func (t Tile) RequiredValue() int {
	var requiredValue int = 0
	for direction, c := range t.Connections {
		switch direction {
		case DirectionUp:
			if c.Tile.UsedValue()&int(DirectionDown) == int(DirectionDown) {
				requiredValue += int(DirectionUp)
			}
		case DirectionRight:
			if c.Tile.UsedValue()&int(DirectionLeft) == int(DirectionLeft) {
				requiredValue += int(DirectionRight)
			}
		case DirectionDown:
			if c.Tile.UsedValue()&int(DirectionUp) == int(DirectionUp) {
				requiredValue += int(DirectionDown)
			}
		case DirectionLeft:
			if c.Tile.UsedValue()&int(DirectionRight) == int(DirectionRight) {
				requiredValue += int(DirectionLeft)
			}
		default:
			panic("No valid case found")
		}
	}
	return requiredValue
}
func (t Tile) PossibleValue() int {
	var possibleValue int = 0
	for direction, c := range t.Connections {
		switch direction {
		case DirectionUp:
			if c.Tile.OpenValue()&int(DirectionDown) == int(DirectionDown) {
				possibleValue += int(DirectionUp)
			}
		case DirectionRight:
			if c.Tile.OpenValue()&int(DirectionLeft) == int(DirectionLeft) {
				possibleValue += int(DirectionRight)
			}
		case DirectionDown:
			if c.Tile.OpenValue()&int(DirectionUp) == int(DirectionUp) {
				possibleValue += int(DirectionDown)
			}
		case DirectionLeft:
			if c.Tile.OpenValue()&int(DirectionRight) == int(DirectionRight) {
				possibleValue += int(DirectionLeft)
			}
		default:
			panic("No valid case found")
		}
	}
	return possibleValue
}

func (t Tile) UsedValue() int {
	value := t.OpenValue()
	if value == 15 {
		return 0
	}
	return value

}

func (t Tile) OpenValue() int {
	return map[string]int{
		"|": 5,
		"-": 10,
		"F": 6,
		"7": 12,
		"L": 3,
		"J": 9,
		".": 15,
		"#": 0,
	}[t.Char]
}

func (t *Tile) DeductValue(mainboard Mainboard) bool {
	if t.IsKnown() {
		return false
	}

	switch t.RequiredValue() {
	case 3:
		t.Char = "L"
	case 5:
		t.Char = "|"
	case 6:
		t.Char = "F"
	case 9:
		t.Char = "J"
	case 10:
		t.Char = "-"
	case 12:
		t.Char = "7"
	default:
		t.Char = "."
	}

	if t.Char == "." {
		switch t.PossibleValue() {
		case 3:
			t.Char = "L"
		case 5:
			t.Char = "|"
		case 6:
			t.Char = "F"
		case 9:
			t.Char = "J"
		case 10:
			t.Char = "-"
		case 12:
			t.Char = "7"
		default:
			t.Char = "."
		}
	}

	if t.IsKnown() {
		return true
	}
	return false
}

func DeduceValuesAllTiles(m Mainboard) {
	var updated bool = true

	for updated {
		updated = false
		for y := range m.MaxY + 1 {
			for x := range m.MaxX + 1 {
				if m.Tiles[image.Pt(x, y)].DeductValue(m) {
					updated = true
				}
			}
		}
	}
}

func ParseInput(lines []string) Mainboard {
	var mainboard Mainboard = Mainboard{
		MaxX:  0,
		MaxY:  0,
		Tiles: make(map[image.Point]*Tile),
	}

	for y, line := range lines {
		for x, char := range strings.Split(line, "") {
			newTile := Tile{
				Location:      image.Pt(x, y),
				Char:          char,
				IsObstruction: char == "#",
				IsDamaged:     char == ".",
				Connections:   make(map[Direction]Connection),
			}
			switch char {
			case "#":
				newTile.IsObstruction = true
			case ".":
				newTile.IsDamaged = true
			}

			mainboard.Tiles[image.Pt(x, y)] = &newTile
			mainboard.MaxX = max(mainboard.MaxX, x)
		}
		mainboard.MaxY = max(mainboard.MaxY, y)
	}

	// Link all tiles
	for y := range mainboard.MaxY + 1 {
		for x := range mainboard.MaxX + 1 {
			currentTile := mainboard.Tiles[image.Pt(x, y)]
			if !currentTile.IsKnown() {
				for direction, vector := range vectors {
					if n, ok := mainboard.Tiles[currentTile.Location.Add(vector)]; ok {
						conn := currentTile.Connections[direction]
						conn.Tile = n
						currentTile.Connections[direction] = conn
					}
				}
			}
		}
	}

	return mainboard
}

func solve(filePath string) {
	lines := utils.ReadFileAsLines(filePath)
	mainboard := ParseInput(lines)

	DeduceValuesAllTiles(mainboard)
	fmt.Printf("mainboard.PrintTimeMs(): %v\n", mainboard.PrintTimeMs())
}

func init() {
	runner.Register(Day, solve)
}
