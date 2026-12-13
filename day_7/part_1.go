package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/rrichy/advent-of-code-2026/utils"
)

type instruction struct {
	x  int
	y  int
	dx int
	dy int
	p1 string
	p2 string
}

func getCoordinates(instructions map[string]instruction, loc string) (int, int) {
	coor := instructions[loc]

	if coor.p1 != "" && coor.p2 != "" {
		p1x, p1y := getCoordinates(instructions, coor.p1)
		p2x, p2y := getCoordinates(instructions, coor.p2)
		return (p1x + p2x) / 2, (p1y + p2y) / 2
	}

	if coor.p1 != "" && coor.p2 == "" {
		p1x, p1y := getCoordinates(instructions, coor.p1)
		return p1x + coor.dx, p1y + coor.dy
	}

	return coor.x, coor.y
}

func Part1(input string) string {
	defer func(t time.Time) {
		log.Println("time", time.Since(t))
	}(time.Now())

	instructions := make(map[string]instruction, 0)
	for line := range strings.SplitSeq(input, "\n") {
		splitted := strings.Split(line, " ")
		loc := splitted[0]

		ins := instruction{}
		// 0, 1, 2, 3
		// "F is at 9960,13817" +
		switch splitted[2] {
		case "at":
			split := strings.Split(splitted[3], ",")
			ins.x = utils.MustAtoi(split[0])
			ins.y = utils.MustAtoi(split[1])
			// 0, 1, 2, 3, 4, 5
			// "D is between E and B",
		case "between":
			ins.p1 = splitted[3]
			ins.p2 = splitted[5]
			// 0, 1, 2, 3, 4
			// "B is +17,-161 from A" +
		default:
			split := strings.Split(splitted[2], ",")
			ins.dx = utils.MustAtoi(split[0])
			ins.dy = utils.MustAtoi(split[1])
			ins.p1 = splitted[4]
		}

		instructions[loc] = ins
	}

	x, y := getCoordinates(instructions, "SHOVEL")

	return fmt.Sprintf("%d,%d", x, y)
}
