package main

import (
	"fmt"
	"log"
	"math"
	"strings"
	"time"
)

func Part1(input string) int {
	defer func(t time.Time) {
		log.Println("time", time.Since(t))
	}(time.Now())

	rooms := make(map[RoomLabel]Room, 0)
	labels := make([]RoomLabel, 0)
	for r := range strings.SplitSeq(input, "\n\n\n") {
		chunk := strings.Split(r, "\n\n")

		label, diagram1, diagram2 := parseChunk(chunk)

		// Identifying the openings
		// Get distances from an opening side to another side
		// L <-> R, L <-> T, L <-> D, T <-> R, T <-> D, R <-> D
		t, l, r, d := getOpenings(diagram2)
		th := generateHeuristicMap(diagram2, t)
		lh := generateHeuristicMap(diagram2, l)
		rh := generateHeuristicMap(diagram2, r)
		dh := generateHeuristicMap(diagram2, d)

		rooms[label] = Room{
			label,
			diagram1,
			diagram2,
			[4]Point2D{t, l, r, d},
			[4]map[Point2D]int{th, lh, rh, dh},
		}
		labels = append(labels, label)
	}

	recursion := 1
	count := 0
	for range recursion {
		fmt.Println("recur")
		for _, label := range labels {
			fmt.Println("label", string(label))

			distance := djikstra(rooms, label)
			count += distance
			fmt.Println(distance)
		}
	}

	return count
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

func djikstra(rooms map[RoomLabel]Room, mainRoomLabel RoomLabel) int {
	fmt.Println("room", string(mainRoomLabel))

	template := rooms[mainRoomLabel]

	least := math.MaxInt
	for y := range template.diagram1 {
		fmt.Printf("Starting at %d,%d\n", 0, y)
		start := Point2D{0, y}
		var fromStart Node

		queue := make([]Node, 0)
		queue = append(queue, Node{start, 0, LEFT, nil})

		for len(queue) > 0 {
			origin := queue[0]
			queue = queue[1:]
			for _, dir := range DIRECTIONS {
				pos := origin.pos.add(Point2D(dir))
				if !template.diagram1.valid(pos) {
					continue
				}
				room := rooms[RoomLabel(template.diagram1.get(origin.pos))]
				d := room.move(origin.startFrom, dir.eng())
				if d != 0 {
					// entering a room adds 1 move
					node := Node{pos, origin.cost + d + 1, dir.eng().opposite(), &origin}
					queue = append(queue, node)

					// check if the current room is the right most and can exit to the right
					lastRoom := pos.x == len(template.diagram1[0])-1
					destRoom := rooms[RoomLabel(template.diagram1.get(node.pos))]
					exitCost := destRoom.move(node.startFrom, RIGHT)
					if lastRoom && exitCost > 0 && (fromStart.cost == 0 || node.origin.cost+exitCost < fromStart.cost) {
						node.cost += exitCost
						fmt.Println(origin, node)
						fromStart = node
					}
				}
			}
		}

		if fromStart.cost != 0 && fromStart.cost < least {
			least = fromStart.cost
		}
	}

	return least
}
