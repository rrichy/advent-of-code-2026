package main

import (
	"log"
	"strings"
	"time"

	"github.com/rrichy/advent-of-code-2026/utils"
)

func Part1(input string) int {
	defer func(t time.Time) {
		log.Println("time", time.Since(t))
	}(time.Now())

	input = strings.TrimSpace(input)
	connections := make(map[string]map[string]bool, 0)
	for line := range strings.SplitSeq(input, "\n") {
		rest := strings.Split(line, "-")
		a := rest[0]

		if connections[a] == nil {
			connections[a] = make(map[string]bool, 0)
		}

		rest = strings.Split(rest[1], ",")
		for _, b := range rest {
			connections[a][b] = true

			// Since the connections are done ortogonally, and the rest of the lights
			// is connnected to a, there is no way the rest of the lights are connnected
			// to each other
			if connections[b] == nil {
				connections[b] = make(map[string]bool, 0)
			}

			connections[b][a] = true
		}
	}

	for len(connections) > 1 {
		edges := make([]string, 0)
		for a := range connections {
			if len(connections[a]) < 4 {
				edges = append(edges, a)
			}
		}

		for _, a := range edges {
			for b := range connections[a] {
				delete(connections[b], a)
			}
			delete(connections, a)
		}
	}

	for a := range connections {
		return utils.MustAtoi(a)
	}

	return 0
}
