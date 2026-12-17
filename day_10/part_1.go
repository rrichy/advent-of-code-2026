package main

import (
	"fmt"
	"log"
	"strings"
	"time"
)

type Position struct {
	x, y int
}

type Robot = Position

func (p *Position) key() string {
	return fmt.Sprintf("%d:%d", p.x, p.y)
}

func (p *Position) add(p2 Position) Position {
	return Position{p.x + p2.x, p.y + p2.y}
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
			cost += getHeuristicMap(region, shelters[i])[robot.key()]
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

func getHeuristicMap(region [][]rune, shelter Position) map[string]int {
	directions := []Position{
		{0, -1},
		{-1, 0},
		{1, 0},
		{0, 1},
	}

	heuristicMap := make(map[string]int, 0)
	queue := make([]Position, 0)
	queue = append(queue, shelter)

	for len(queue) > 0 {
		origin := queue[0]
		queue = queue[1:]
		for _, dir := range directions {
			position := origin.add(dir)
			if region[position.y][position.x] != '#' && heuristicMap[position.key()] == 0 {
				heuristicMap[position.key()] = heuristicMap[origin.key()] + 1
				queue = append(queue, position)
			}
		}
	}
	heuristicMap[shelter.key()] = 0

	return heuristicMap
}
