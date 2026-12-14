package main

import (
	"log"
	"maps"
	"math"
	"strings"
	"time"
)

type Position struct {
	x, y int
}

func Part1(input string) int {
	defer func(t time.Time) {
		log.Println("time", time.Since(t))
	}(time.Now())

	regions, robots, shelters := parseInput(input)

	product := 1
	for r, region := range regions {
		robots := robots[r]
		shelters := shelters[r]

		cost := 0
		for i, robot := range robots {
			cost += len(traverse(make(map[Position]bool, 0), region, robot, shelters[i])) - 1
		}

		product *= cost
	}

	return product
}

func parseInput(input string) ([][][]rune, [][]Position, [][]Position) {
	var regions [][][]rune
	robots := make([][]Position, 0)
	shelters := make([][]Position, 0)

	for r, region := range strings.Split(input, "\n\n") {
		regions = append(regions, make([][]rune, 0))
		robots = append(robots, make([]Position, 0))
		shelters = append(shelters, make([]Position, 0))
		for y, row := range strings.Split(region, "\n") {
			regions[r] = append(regions[r], []rune(row))
			for x, ch := range row {
				if ch == '@' {
					robots[r] = append(robots[r], Position{x, y})
				}
				if ch == 'S' {
					shelters[r] = append(shelters[r], Position{x, y})
				}
			}
		}
	}
	return regions, robots, shelters
}

func canMoveTo(visited map[Position]bool, region [][]rune, pos Position) bool {
	if visited[pos] || region[pos.y][pos.x] == '#' {
		return false
	}
	return true
}

// func moveToShelterCost(region [][]rune, robot, shelter Position) int {
// 	// t, l, r, b := getAdjacent(region, robot.x, robot.y)
// 	// min(moveCost(, region [][]rune, x int, y int))
//
// 	// traverse(make(map[]), region [][]rune, x int, y int)
// 	return len(traverse(make(map[Position]bool, 0), region, robot.x, robot.y))
//
// 	// return 0
// }

func traverse(visited map[Position]bool, region [][]rune, pos, shelter Position) map[Position]bool {
	if canMoveTo(visited, region, pos) {
		visited[pos] = true
		if region[pos.y][pos.x] == 'S' {
			return visited
		}
	} else {
		return visited
	}

	directions := []map[Position]bool{
		traverse(maps.Clone(visited), region, Position{pos.x, pos.y - 1}, shelter),
		traverse(maps.Clone(visited), region, Position{pos.x - 1, pos.y}, shelter),
		traverse(maps.Clone(visited), region, Position{pos.x + 1, pos.y}, shelter),
		traverse(maps.Clone(visited), region, Position{pos.x, pos.y + 1}, shelter),
	}

	i, least := 0, math.MaxInt
	for j, direction := range directions {
		if count := len(direction); count < least && direction[shelter] {
			least = count
			i = j
		}
	}

	return directions[i]
}
