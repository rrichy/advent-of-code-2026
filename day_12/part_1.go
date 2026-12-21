package main

import (
	"log"
	"maps"
	"strings"
	"time"
)

func Part1(input string) int {
	defer func(t time.Time) {
		log.Println("time", time.Since(t))
	}(time.Now())

	gridCosts := make(map[rune]map[Direction]map[Direction]int, 0)
	templates := make(map[rune]Plane, 0)
	for r := range strings.SplitSeq(input, "\n\n\n") {
		chunk := strings.Split(r, "\n\n")

		label, template, grid := parseChunk(chunk)

		gridCosts[label] = getGridCosts(grid)
		templates[label] = template
	}

	templateCosts := make(map[rune]map[Direction]map[Direction]int, 0)
	for room, template := range templates {
		templateCosts[room] = getTemplateCosts(gridCosts, template)
	}

	m := make(map[rune]map[Direction]map[Direction]int, 0)
	recursion := 8
	for range recursion {
		for room, template := range templates {
			m[room] = getTemplateCosts(templateCosts, template)
		}
		templateCosts = deepClone(m)
	}

	return m['T'][LEFT][RIGHT]
}

func parseChunk(chunk []string) (rune, Plane, Plane) {
	room := rune(chunk[0][6])

	diagram1 := make([][]rune, 0)
	for line := range strings.SplitSeq(chunk[1], "\n") {
		diagram1 = append(diagram1, []rune(line))
	}

	diagram2 := make([][]rune, 0)
	for line := range strings.SplitSeq(chunk[2], "\n") {
		diagram2 = append(diagram2, []rune(line))
	}

	return room, diagram1, diagram2
}

func getGridCosts(grid Plane) map[Direction]map[Direction]int {
	t, l, r, b := getOpenings(grid)
	th := generateHeuristicMap(grid, t)
	lh := generateHeuristicMap(grid, l)
	rh := generateHeuristicMap(grid, r)
	dh := generateHeuristicMap(grid, b)

	costs := map[Direction]map[Direction]int{
		UP: {
			LEFT:  th[l],
			RIGHT: th[r],
			DOWN:  th[b],
		},
		LEFT: {
			UP:    lh[t],
			RIGHT: lh[r],
			DOWN:  lh[b],
		},
		RIGHT: {
			UP:   rh[t],
			LEFT: rh[l],
			DOWN: rh[b],
		},
		DOWN: {
			UP:    dh[t],
			LEFT:  dh[l],
			RIGHT: dh[r],
		},
	}

	return costs
}

func getTemplateCosts(roomsGridCosts map[rune]map[Direction]map[Direction]int, template Plane) map[Direction]map[Direction]int {
	costs := map[Direction]map[Direction]int{
		UP:    make(map[Direction]int, 0),
		LEFT:  make(map[Direction]int, 0),
		RIGHT: make(map[Direction]int, 0),
		DOWN:  make(map[Direction]int, 0),
	}

	getCosts := func(queue []Node) {
		fromDir := queue[0].startFrom
		for len(queue) > 0 {
			origin := queue[0]
			queue = queue[1:]
			for _, dir := range DIRECTIONS {
				pos := origin.pos.add(Point2D(dir))
				if !template.valid(pos) {
					continue
				}
				gridCosts := roomsGridCosts[template.get(origin.pos)]
				d := gridCosts[origin.startFrom][dir.eng()]
				if d != 0 {
					// entering a room adds 1 move
					node := Node{pos, origin.cost + d + 1, dir.eng().opposite(), &origin}

					// check if the current room is a side
					edge, dirs := isEdge(template, pos)
					if edge {
						label := template.get(node.pos)
						destRoom := roomsGridCosts[label]
						for _, d := range dirs {
							exitCost := destRoom[node.startFrom][d]
							finalCost := node.cost + exitCost
							if exitCost > 0 && (costs[fromDir][d] == 0 || finalCost < costs[fromDir][d]) {
								node.cost = finalCost
								costs[fromDir][d] = node.cost
							}
						}
					}

					queue = append(queue, node)
				}
			}
		}
	}

	for x := range template[0] {
		getCosts([]Node{{Point2D{x, 0}, 0, UP, nil}})
		getCosts([]Node{{Point2D{x, len(template) - 1}, 0, DOWN, nil}})
	}

	for y := range template {
		getCosts([]Node{{Point2D{0, y}, 0, LEFT, nil}})
		getCosts([]Node{{Point2D{len(template[0]) - 1, y}, 0, RIGHT, nil}})
	}

	return costs
}

// Determines if a pos is an edge and also returns which directions the exit/s might be
func isEdge(template Plane, pos Point2D) (bool, []Direction) {
	edge, dir := false, make([]Direction, 0)
	if pos.x == 0 {
		edge = true
		dir = append(dir, LEFT)
	}
	if pos.y == 0 {
		edge = true
		dir = append(dir, UP)
	}
	if pos.x == len(template[0])-1 {
		edge = true
		dir = append(dir, RIGHT)
	}
	if pos.y == len(template)-1 {
		edge = true
		dir = append(dir, DOWN)
	}

	return edge, dir
}

func getOpenings(diagram Plane) (Point2D, Point2D, Point2D, Point2D) {
	var t, l, r, d Point2D
	for x, ch := range diagram[0] {
		if ch == '.' {
			t = Point2D{x, 0}
		}
		if y := len(diagram) - 1; diagram[y][x] == '.' {
			d = Point2D{x, y}
		}
	}

	for y, row := range diagram {
		if row[0] == '.' {
			l = Point2D{0, y}
		}
		if x := len(row) - 1; row[x] == '.' {
			r = Point2D{x, y}
		}
	}

	return t, l, r, d
}

func generateHeuristicMap(diagram Plane, start Point2D) map[Point2D]int {
	heuristicMap := make(map[Point2D]int, 0)
	queue := make([]Point2D, 0)
	queue = append(queue, start)

	for len(queue) > 0 {
		origin := queue[0]
		queue = queue[1:]
		for _, dir := range DIRECTIONS {
			pos := origin.add(Point2D(dir))
			if diagram.get(pos) != '#' && heuristicMap[pos] == 0 {
				heuristicMap[pos] = heuristicMap[origin] + 1
				queue = append(queue, pos)
			}
		}
	}
	heuristicMap[start] = 0

	return heuristicMap
}

type Node struct {
	pos       Point2D
	cost      int
	startFrom Direction
	origin    *Node
}

func deepClone(m map[rune]map[Direction]map[Direction]int) map[rune]map[Direction]map[Direction]int {
	clone := make(map[rune]map[Direction]map[Direction]int, len(m))

	for k1, v1 := range m {
		clone[k1] = make(map[Direction]map[Direction]int, len(v1))
		for k2, v2 := range v1 {
			clone[k1][k2] = make(map[Direction]int, len(v2))
			maps.Copy(clone[k1][k2], v2)
		}
	}

	return clone
}
