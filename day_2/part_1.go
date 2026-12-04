package main

import (
	"log"
	"time"
)

func Part1(input string) int {
	defer func(t time.Time) {
		log.Println("time", time.Since(t))
	}(time.Now())

	m := make(map[rune]int)
	for i, r := range []rune("roygbv") {
		m[r] = i
	}

	distance := 0
	for i, ch := range input {
		origin := 'r'
		if i > 0 {
			origin = rune(input[i-1])
		}

		if ch == origin {
			distance += len(m)
		} else {
			distance += (len(m) + m[ch] - m[origin]) % len(m)
		}
	}

	return distance
}
