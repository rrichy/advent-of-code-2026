package main

import (
	"log"
	"strings"
	"time"

	"github.com/rrichy/advent-of-code-2026/utils"
)

func Part1(input string) string {
	defer func(t time.Time) {
		log.Println("time", time.Since(t))
	}(time.Now())

	splits := strings.Split(strings.ReplaceAll(input, "\n", " "), " ")
	seed, start, length := splits[1], utils.MustAtoi(splits[4]), utils.MustAtoi(splits[7])

	for i := 0; len(seed) < start+length; i++ {
		size := i + 1
		chunk := seed[i : i+size]
		for j := len(chunk) - 1; j >= 0; j-- {
			seed = seed + chunk[j:j+1]
		}
	}

	return seed[start-1 : start+length-1]
}
