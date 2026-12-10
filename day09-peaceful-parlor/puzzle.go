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
	for direction, n := range t.Connections {
		switch direction {
		case DirectionUp:
			if n.Tile.UsedValue()&int(DirectionDown) == int(DirectionDown) {
				requiredValue += int(DirectionUp)
			}
		case DirectionRight:
			if n.Tile.UsedValue()&int(DirectionLeft) == int(DirectionLeft) {
				requiredValue += int(DirectionRight)
			}
		case DirectionDown:
			if n.Tile.UsedValue()&int(DirectionUp) == int(DirectionUp) {
				requiredValue += int(DirectionDown)
			}
		case DirectionLeft:
			if n.Tile.UsedValue()&int(DirectionRight) == int(DirectionRight) {
				requiredValue += int(DirectionLeft)
			}
		default:
			panic("No valid case found")
		}
	}
}

func (t Tile) UsedValue() int {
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

	// Update the received tile with the connections from its surrounding tiles
	if conn := t.Connections[DirectionUp]; conn.Tile != nil && !conn.Tile.Connections[DirectionDown].IsOpen {
		conn.IsOpen = false
		t.Connections[DirectionUp] = conn
	}
	if conn := t.Connections[DirectionRight]; conn.Tile != nil && !conn.Tile.Connections[DirectionLeft].IsOpen {
		conn.IsOpen = false
		t.Connections[DirectionRight] = conn
	}
	if conn := t.Connections[DirectionDown]; conn.Tile != nil && !conn.Tile.Connections[DirectionUp].IsOpen {
		conn.IsOpen = false
		t.Connections[DirectionDown] = conn
	}
	if conn := t.Connections[DirectionLeft]; conn.Tile != nil && !conn.Tile.Connections[DirectionRight].IsOpen {
		conn.IsOpen = false
		t.Connections[DirectionLeft] = conn
	}

	openConn := 0
	if t.Connections[DirectionUp].IsOpen {
		openConn += 1
	}
	if t.Connections[DirectionRight].IsOpen {
		openConn += 2
	}
	if t.Connections[DirectionDown].IsOpen {
		openConn += 4
	}
	if t.Connections[DirectionLeft].IsOpen {
		openConn += 8
	}

	switch openConn {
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

	if t.Location.X == 1 && t.Location.Y == 0 {
		fmt.Printf("(1,0): openConn: %v\n", openConn)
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
	_ = lines
}

func init() {
	runner.Register(Day, solve)
}
