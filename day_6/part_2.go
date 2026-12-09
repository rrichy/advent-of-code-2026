package main

import (
	"fmt"
	"log"
	"math"
	"strings"
	"time"
)

func Part2(input string) string {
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

	// settings a corner to be 0, 0 and as a starting point
	current := ""
	for a := range connections {
		if len(connections[a]) == 2 {
			current = a
			break
		}
	}

	visited := make(map[string]bool, 0)
	countUnvisited := func(light string) int {
		v := len(connections[light])
		for a := range connections[light] {
			if visited[a] {
				v--
			}
		}

		return v
	}

	// x, y, distance from a edge
	kC := map[string][4]int{
		"1":    {47, 30, 0, 0},
		"2":    {29, 59, 0, 0},
		"3":    {56, 35, 0, 0},
		"2026": {0, 0, 0, 0},
	}

	// Building the graph from top to down, left to right
	size := int(math.Sqrt(float64(len(connections))))
	graph := make([][]string, 0)
	for y := range size {
		graph = append(graph, make([]string, size))
		for x := range size {
			graph[y][x] = current
			visited[current] = true

			if current == "1" || current == "2" || current == "3" || current == "2026" {
				known := kC[current]
				known[2] = x
				known[3] = y
				kC[current] = known
			}

			unvisited := 4
		outer:
			for b := range connections[current] {
				if visited[b] {
					continue
				}

				if x == 0 && y == 0 {
					current = b
					break outer
				}

				if y > 0 && x < size-1 {
					tr := graph[y-1][x+1]
					for c := range connections[tr] {
						if c == b {
							current = b
							break outer
						}
					}
				} else {
					if v := countUnvisited(b); v < unvisited {
						current, unvisited = b, v
					}
				}
			}
		}

		for b := range connections[graph[y][0]] {
			if visited[b] {
				continue
			}

			current = b
		}
	}

	correctOrientation := func() bool {
		return kC["1"][0]-kC["2"][0] == kC["1"][2]-kC["2"][2] &&
			kC["1"][0]-kC["3"][0] == kC["1"][2]-kC["3"][2] &&
			kC["1"][1]-kC["2"][1] == kC["1"][3]-kC["2"][3] &&
			kC["1"][1]-kC["3"][1] == kC["1"][3]-kC["3"][3]
	}

	flipH := func() {
		for k := range kC {
			c := kC[k]
			c[2] = size - 1 - c[2]
			kC[k] = c
		}
	}

	rotate90Cw := func() {
		for k := range kC {
			c := kC[k]
			rise := c[3] - size/2
			run := c[2] - size/2

			rise, run = run, rise*-1

			c[2] = run + size/2
			c[3] = rise + size/2
			kC[k] = c
		}
	}

outer2:
	for range 2 {
		for range 4 {
			if correctOrientation() {
				break outer2
			}

			rotate90Cw()
		}
		flipH()
	}

	x := kC["1"][0] - kC["1"][2] + kC["2026"][2]
	y := kC["1"][1] - kC["1"][3] + kC["2026"][3]

	return fmt.Sprintf("%d,%d", x, y)
}
