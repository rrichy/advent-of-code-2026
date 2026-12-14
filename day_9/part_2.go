package main

import (
	"fmt"
	"log"
	"slices"
	"strings"
	"time"
)

// TODO: Optimize

func Part2(input string) int {
	defer func(t time.Time) {
		log.Println("time", time.Since(t))
	}(time.Now())

	var board [][]rune

	for line := range strings.SplitSeq(input, "\n") {
		board = append(board, []rune(line))
	}

	for fillDeduced(board) {
	}

	fill(board, 0, 0)

	for _, row := range board {
		fmt.Println(string(row))
	}

	return getPrintTime(board)
}

func fill(board [][]rune, x, y int) bool {
	if y >= len(board) {
		return true
	}

	x1 := (x + 1) % len(board[0])
	y1 := y
	if x1 == 0 {
		y1++
	}

	ch := board[y][x]
	if ch != '.' {
		return fill(board, x1, y1)
	}

	possibles := getPossibleTiles(board, x, y)

	if len(possibles) == 0 {
		return false
	}

	success := false
	for _, possible := range possibles {
		board[y][x] = possible

		visits := make(map[int]map[int]bool, 0)
		if isLoop(visits, board, x, y) && !isComplete(board) {
			continue
		}

		success = fill(board, x1, y1)
		if success {
			return true
		}
	}

	if !success {
		board[y][x] = '.'
	}

	return success
}

func isComplete(board [][]rune) bool {
	for _, row := range board {
		if slices.Contains(row, '.') {
			return false
		}
	}
	return true
}

func isTile(ch rune) bool {
	return ch != '.' && ch != '#'
}

func hasBeenVisited(visited map[int]map[int]bool, board [][]rune, x, y int, adj rune) bool {
	dir := visited[y][x]
	if isTile(adj) && !dir {
		return isLoop(visited, board, x, y)
	}

	return dir
}

func isLoop(visited map[int]map[int]bool, board [][]rune, x, y int) bool {
	if visited[y] == nil {
		visited[y] = make(map[int]bool, 0)
	}

	if visited[y][x] {
		return true
	}

	visited[y][x] = true

	ch := board[y][x]
	t, l, r, b := getAdjacentTiles(board, x, y)

	dir1, dir2 := false, false
	switch ch {
	case '|':
		dir1, dir2 = hasBeenVisited(visited, board, x, y-1, t),
			hasBeenVisited(visited, board, x, y+1, b)
	case '-':
		dir1, dir2 = hasBeenVisited(visited, board, x-1, y, l),
			hasBeenVisited(visited, board, x+1, y, r)
	case 'F':
		dir1, dir2 = hasBeenVisited(visited, board, x+1, y, r),
			hasBeenVisited(visited, board, x, y+1, b)
	case '7':
		dir1, dir2 = hasBeenVisited(visited, board, x-1, y, l),
			hasBeenVisited(visited, board, x, y+1, b)
	case 'L':
		dir1, dir2 = hasBeenVisited(visited, board, x, y-1, t),
			hasBeenVisited(visited, board, x+1, y, r)
	case 'J':
		dir1, dir2 = hasBeenVisited(visited, board, x, y-1, t),
			hasBeenVisited(visited, board, x-1, y, l)
	}

	return dir1 && dir2
}
