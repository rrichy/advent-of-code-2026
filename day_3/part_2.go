package main

import (
	"log"
	"strings"
	"time"

	"github.com/rrichy/advent-of-code-2026/utils"
)

func isTree(rows []string, x, y int) bool {
	return utils.SliceGet(rows, y) != "" && utils.SliceGet([]rune(rows[y]), x) == '#'
}

func Part2(input string) int {
	defer func(t time.Time) {
		log.Println("time", time.Since(t))
	}(time.Now())

	input = strings.TrimSpace(input)

	rows := strings.Split(input, "\n")
	height := len(rows)
	width := len(rows[0])

	// largest possible side, s
	largestSide := max(height, width) - 1

	squares := 0
	for sY, row := range rows {
		for sX, ch := range row {
			if ch == '#' {
				for s := largestSide; s > 0; s-- {
					// top-right x and y
					x, y := sX+s, sY
					for x > sX {
						if isTree(rows, x, y) {
							run, rise := x-sX, y-sY
							// bottom-right x and y
							x, y := x-rise, y+run
							if isTree(rows, x, y) {
								// bottom-left x and y
								x, y := x-run, y-rise
								if isTree(rows, x, y) {
									squares++
								}
							}
						}
						x--
						y++
					}
				}
			}
		}
	}

	return squares
}
