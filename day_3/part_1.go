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

	input = strings.TrimSpace(input)

	rows := strings.Split(input, "\n")
	height := len(rows)
	width := len(rows[0])

	squares := 0
	for sY, row := range rows {
		for sX, ch := range row {
			if ch == '#' {
				closestEdge := min(width-sX, height-sY) - 1
				for closestEdge > 0 {
					if rows[sY+closestEdge][sX] == '#' && rows[sY][sX+closestEdge] == '#' && rows[sY+closestEdge][sX+closestEdge] == '#' {
						squares++
					}
					closestEdge--
				}
			}
		}
	}

	return squares
}
