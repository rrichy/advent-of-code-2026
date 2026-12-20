package main

import (
	_ "embed"
	"log"
	"strings"
)

//go:embed input
var input string

//go:embed sample
var sample string

func main() {
	tests := []struct {
		fileName string
		want1    int
		want2    int
	}{
		{sample, 19472200, 0},
	}

	log.Println("========== Part 1 Tests ==========")
	for _, test := range tests {
		got := Part1(strings.TrimSpace(test.fileName))
		if got != test.want1 {
			log.Fatalf("Failed Test:\n%s\n\tGot %d, Want %d\n", test.fileName, got, test.want1)
		}
		log.Printf("Got: %d\n", got)
	}

	log.Println("========== Part 2 Tests ==========")
	for _, test := range tests {
		got := Part2(strings.TrimSpace(test.fileName))
		if got != test.want2 {
			log.Fatalf("Failed Test:\n%s\n\tGot %d, Want %d\n", test.fileName, got, test.want2)
			continue
		}
		log.Printf("Got: %d\n", got)
	}
}

type Point2D struct {
	x, y int
}

func (p1 *Point2D) add(p2 Point2D) Point2D {
	return Point2D{p1.x + p2.x, p1.y + p2.y}
}

func (p1 *Point2D) minus(p2 Point2D) Point2D {
	return Point2D{p2.x - p1.x, p2.y - p1.y}
}

// Basically, where is origin from p1
func (p1 Point2D) directionFrom(origin Point2D) Direction {
	switch origin.minus(p1) {
	case Point2D{0, 1}:
		return UP
	case Point2D{1, 0}:
		return LEFT
	case Point2D{-1, 0}:
		return RIGHT
	default:
		return DOWN
	}
}

type (
	RoomLabel         rune
	Plane             [][]rune
	CardinalDirection Point2D
	Direction         int
)

const (
	UP Direction = iota
	LEFT
	RIGHT
	DOWN
)

func (d Direction) opposite() Direction {
	return [4]Direction{DOWN, RIGHT, LEFT, UP}[d]
}

func (c CardinalDirection) eng() Direction {
	if c == (CardinalDirection{0, -1}) {
		return UP
	}
	if c == (CardinalDirection{-1, 0}) {
		return LEFT
	}
	if c == (CardinalDirection{1, 0}) {
		return RIGHT
	}
	return DOWN
}

func (p Plane) get(pos Point2D) rune {
	if pos.y >= 0 && pos.y < len(p) && pos.x >= 0 && pos.x < len(p[pos.y]) {
		return p[pos.y][pos.x]
	}
	return '#'
}

func (p Plane) valid(pos Point2D) bool {
	return pos.y >= 0 && pos.y < len(p) && pos.x >= 0 && pos.x < len(p[pos.y])
}

type Room struct {
	label              RoomLabel
	diagram1, diagram2 Plane
	openings           [4]Point2D
	heuristics         [4]map[Point2D]int
}

func (r *Room) move(from, to Direction) int {
	return r.heuristics[from][r.openings[to]]
}

var DIRECTIONS = []CardinalDirection{
	{0, -1},
	{-1, 0},
	{1, 0},
	{0, 1},
}
