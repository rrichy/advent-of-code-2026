package main

import (
	"fmt"
	"log"
	"math"
	"slices"
	"strings"
	"time"
)

func Part2(input string) int {
	defer func(t time.Time) {
		log.Println("time", time.Since(t))
	}(time.Now())

	regions, robots, shelters := parseInput(input)

	product := 1
	for r, region := range regions {
		robots := robots[r]
		shelters := shelters[r]

		state := broadcast(region, robots, shelters)
		cost := len(state.instructions)
		fmt.Println(len(state.instructions))

		product *= cost
	}

	return product
}

type State struct {
	// history              map[string]bool
	instructions, robots []Position
	heuristic            int
	steps                int
}

func addQueue(queue []State, state State) []State {
	sorted := append(queue, state)
	slices.SortFunc(sorted, func(a, b State) int {
		if len(a.instructions)+a.heuristic < len(b.instructions)+b.heuristic {
			return -1
		}
		return 1
	})

	return sorted
}

func getMaxHeuristic(heuristicMaps []map[string]int, robots []Robot) int {
	heuristic := 0
	for i, robot := range robots {
		if h := heuristicMaps[i][robot.key()]; h > heuristic {
			heuristic = h
		}
	}
	return heuristic
}

func broadcast(region [][]rune, robots, shelters []Position) State {
	heuristicMaps := make([]map[string]int, len(robots))
	for i, shelter := range shelters {
		heuristicMaps[i] = getHeuristicMap(region, shelter)
	}

	initialState := State{
		make([]Position, 0),
		robots,
		getMaxHeuristic(heuristicMaps, robots),
		0,
	}
	queue := []State{initialState}
	countToState := make(map[string]*int, 0)
	count := len(initialState.instructions)
	countToState[key(initialState.robots...)] = &count

	directions := []Position{
		{0, -1},
		{-1, 0},
		{1, 0},
		{0, 1},
	}

	for len(queue) > 0 {
		state := queue[0]
		queue = queue[1:]

		if key(state.robots...) == key(shelters...) {
			return state
		}

		for _, dir := range directions {
			positions := make([]Position, 0)
			for _, origin := range state.robots {
				pos := origin.add(dir)
				if region[pos.y][pos.x] != '#' {
					positions = append(positions, pos)
				} else {
					positions = append(positions, Position{origin.x, origin.y})
				}
			}

			count := countToState[key(positions...)]
			if count == nil {
				a := math.MaxInt
				count = &a
			}
			newState := State{
				append(state.instructions, dir),
				positions,
				getMaxHeuristic(heuristicMaps, positions),
				len(state.instructions) + 1,
			}

			if c := len(newState.instructions); c < *count {
				queue = addQueue(queue, newState)
				countToState[key(positions...)] = &c
			}
		}
	}

	return initialState
}

func key(positions ...Position) string {
	pos := make([]string, 0)
	for _, position := range positions {
		pos = append(pos, fmt.Sprintf("%d:%d", position.x, position.y))
	}

	return strings.Join(pos, ",")
}
