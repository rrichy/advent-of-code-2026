package main

import (
	"log"
	"slices"
	"strings"
	"time"
)

func Part1(input string) int {
	defer func(t time.Time) {
		log.Println("time", time.Since(t))
	}(time.Now())

	var board [][]rune

	for line := range strings.SplitSeq(input, "\n") {
		board = append(board, []rune(line))
	}

	for fillDeduced(board) {
	}

	return getPrintTime(board)
}

func fillDeduced(board [][]rune) bool {
	modified := false
	for y, row := range board {
		for x, ch := range row {
			if ch == '.' {
				possibilities := getPossibleTiles(board, x, y)
				if len(possibilities) != 1 {
					continue
				}

				board[y][x] = possibilities[0]
				modified = true
			}
		}
	}
	return modified
}

func getPrintTime(board [][]rune) int {
	base := map[rune]int{
		'|': 2,
		'-': 3,
		'F': 5,
		'7': 7,
		'L': 11,
		'J': 13,
	}

	time := 0
	for y, row := range board {
		for x, ch := range row {
			factor := (1 + y + x*1000)
			time += factor * base[ch]
		}
	}

	return time
}

func safeGet[T any](arr []T, i int, fallback T) T {
	if i >= 0 && i < len(arr) {
		return arr[i]
	}
	return fallback
}

func getAdjacentTiles(board [][]rune, x, y int) (rune, rune, rune, rune) {
	top := safeGet([]rune(safeGet(board, y-1, []rune(""))), x, '#')
	bottom := safeGet([]rune(safeGet(board, y+1, []rune(""))), x, '#')
	left := safeGet([]rune(board[y]), x-1, '#')
	right := safeGet([]rune(board[y]), x+1, '#')

	return top, left, right, bottom
}

func removeItems[T comparable](arr []T, items ...T) []T {
	arr2 := arr
	// arr2 := slices.Clone(arr)
	for _, item := range items {
		if i := slices.Index(arr, item); i >= 0 {
			arr2 = append(arr2[:i], arr2[i+1:]...)
		}
	}

	return arr2
}

func getPossibleTiles(board [][]rune, x, y int) []rune {
	t, l, r, b := getAdjacentTiles(board, x, y)

	// A tile would connect exactly two adjacent tiles
	possible := []rune("|-F7LJ")

	switch t {
	case '#', '-', 'L', 'J':
		possible = removeItems(possible, []rune("|LJ")...)
	case '|', 'F', '7':
		possible = removeItems(possible, []rune("-F7")...)
	}

	switch l {
	case '#', '|', '7', 'J':
		possible = removeItems(possible, []rune("-7J")...)
	case '-', 'F', 'L':
		possible = removeItems(possible, []rune("|FL")...)
	}

	switch r {
	case '#', '|', 'F', 'L':
		possible = removeItems(possible, []rune("-FL")...)
	case '-', '7', 'J':
		possible = removeItems(possible, []rune("|7J")...)
	}

	switch b {
	case '#', '-', 'F', '7':
		possible = removeItems(possible, []rune("|F7")...)
	case '|', 'L', 'J':
		possible = removeItems(possible, []rune("-LJ")...)
	}

	return possible
}
