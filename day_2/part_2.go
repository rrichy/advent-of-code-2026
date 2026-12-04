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
	for i, r := range []rune("roygbv") {
		m[r] = i
	}

	counter := make(map[rune]int)
	for _, ch := range input {
		counter[ch]++
	}

	distance := 0
	origin := 'r'

	if counter['r'] > 0 {
		distance += counter['r'] * 6
	}

	if counter['v'] > 0 {
		distance += (len(m) + m['v'] - m[origin]) % len(m)
		distance += (counter['v'] - 1) * 6
		origin = 'v'
	}

	if counter['b'] > 0 {
		distance += (len(m) + m['b'] - m[origin]) % len(m)
		distance += (counter['b'] - 1) * 6
		origin = 'b'
	}

	if counter['g'] > 0 {
		distance += (len(m) + m['g'] - m[origin]) % len(m)
		distance += (counter['g'] - 1) * 6
		origin = 'g'
	}

	if counter['y'] > 0 {
		distance += (len(m) + m['y'] - m[origin]) % len(m)
		distance += (counter['y'] - 1) * 6
		origin = 'y'
	}

	if counter['o'] > 0 {
		distance += (len(m) + m['o'] - m[origin]) % len(m)
		distance += (counter['o'] - 1) * 6
	}

	return distance
}
