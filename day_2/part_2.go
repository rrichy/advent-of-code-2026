package main

import (
	"log"
	"time"
)

func Part2(input string) int {
	defer func(t time.Time) {
		log.Println("time", time.Since(t))
	}(time.Now())

	m := make(map[rune]int)
	for i, r := range "roygbv" {
		m[r] = i
	}

	counter := make(map[rune]int)
	for _, ch := range input {
		counter[ch]++
	}

	distance := 0
	origin := 'r'
	for _, ch := range "rvbgyo" {
		if counter[ch] > 0 {
			if ch == origin {
				distance += len(m)
			} else {
				distance += (len(m) + m[ch] - m[origin]) % len(m)
			}
			distance += (counter[ch] - 1) * 6
			origin = ch
		}
	}

	return distance
}
