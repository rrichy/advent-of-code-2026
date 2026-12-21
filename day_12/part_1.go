package main

import (
	"log"
	"strings"
	"time"
)

func Part1(input string) int {
	defer func(t time.Time) {
		log.Println("time", time.Since(t))
	}(time.Now())

	rooms := make(map[RoomLabel]Room, 0)
	labels := make([]RoomLabel, 0)
	roomsGridCosts := make(map[rune]map[Direction]map[Direction]int, 0)
	var template Plane
	for r := range strings.SplitSeq(input, "\n\n\n") {
		chunk := strings.Split(r, "\n\n")

		label, t, grid := parseChunk(chunk)

		if len(template) == 0 {
			template = t
		}

		// Identifying the openings
		// Get distances from an opening side to another side
		// L <-> R, L <-> T, L <-> D, T <-> R, T <-> D, R <-> D
		// t, l, r, d := getOpenings(diagram2)
		// th := generateHeuristicMap(diagram2, t)
		// lh := generateHeuristicMap(diagram2, l)
		// rh := generateHeuristicMap(diagram2, r)
		// dh := generateHeuristicMap(diagram2, d)

		rooms[label] = Room{
			label,
			t,
			grid,
			[4]Point2D{},
			[4]map[Point2D]int{},
			// [4]Point2D{t, l, r, d},
			// [4]map[Point2D]int{th, lh, rh, dh},
		}
		labels = append(labels, label)

		roomsGridCosts[rune(label)] = getGridCosts(grid)
	}

	var m map[Direction]map[Direction]int
	recursion := 1
	for range recursion {
		// 	fmt.Println("recur")

		m = getTemplateCosts(roomsGridCosts, template)
		// for k, room := range rooms {
		// t, l, r, d := getOpenings(room.grid)
		// th := generateHeuristicMap(diagram2, t)
		// lh := generateHeuristicMap(diagram2, l)
		// rh := generateHeuristicMap(diagram2, r)
		// dh := generateHeuristicMap(diagram2, d)
		// }

		// for _, label := range labels {
		// 	fmt.Println("label", string(label))
		//
		// 	distance := djikstra(rooms, template)
		// 	count += distance
		// 	fmt.Println(distance)
		// }
	}

	return m[LEFT][RIGHT]
}

func parseChunk(chunk []string) (RoomLabel, Plane, Plane) {
	room := RoomLabel(chunk[0][6])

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
					queue = append(queue, node)

					// check if the current room is a side
					edge, dirs := isEdge(template, pos)
					if edge {
						destRoom := roomsGridCosts[template.get(node.pos)]
						for _, d := range dirs {
							exitCost := destRoom[node.startFrom][d]
							if exitCost > 0 && (costs[fromDir][d] == 0 || node.origin.cost+exitCost < costs[fromDir][d]) {
								node.cost += exitCost
								costs[fromDir][d] = node.cost
							}
						}
					}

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

// func djikstra(rooms map[RoomLabel]Room, template Plane) int {
// 	fmt.Println("template", template)
//
// 	least := math.MaxInt
// 	for y := range template {
// 		fmt.Printf("Starting at %d,%d\n", 0, y)
// 		start := Point2D{0, y}
// 		var fromStart Node
//
// 		queue := make([]Node, 0)
// 		queue = append(queue, Node{start, 0, LEFT, nil})
//
// 		for len(queue) > 0 {
// 			origin := queue[0]
// 			queue = queue[1:]
// 			for _, dir := range DIRECTIONS {
// 				pos := origin.pos.add(Point2D(dir))
// 				if !template.valid(pos) {
// 					continue
// 				}
// 				room := rooms[RoomLabel(template.get(origin.pos))]
// 				d := room.move(origin.startFrom, dir.eng())
// 				if d != 0 {
// 					// entering a room adds 1 move
// 					node := Node{pos, origin.cost + d + 1, dir.eng().opposite(), &origin}
// 					queue = append(queue, node)
//
// 					// check if the current room is the right most and can exit to the right
// 					lastRoom := pos.x == len(template[0])-1
// 					destRoom := rooms[RoomLabel(template.get(node.pos))]
// 					exitCost := destRoom.move(node.startFrom, RIGHT)
// 					if lastRoom && exitCost > 0 && (fromStart.cost == 0 || node.origin.cost+exitCost < fromStart.cost) {
// 						node.cost += exitCost
// 						fmt.Println(origin, node)
// 						fromStart = node
// 					}
// 				}
// 			}
// 		}
//
// 		if fromStart.cost != 0 && fromStart.cost < least {
// 			least = fromStart.cost
// 		}
// 	}
//
// 	return least
// }
