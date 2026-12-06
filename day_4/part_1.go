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

	instructions := 0
	for code := range strings.SplitSeq(input, "\n") {
	outerLoop:
		for patLen := 1; patLen <= len(code); patLen++ {
			pattern := make([]rune, patLen)
			valid := true
			for i := 0; i < len(code); i++ {
				ch := rune(code[i])
				if ch == '?' {
					continue
				} else {
					index := i % patLen
					if pattern[index] == rune(0) {
						pattern[index] = ch
					} else if pattern[index] != ch {
						valid = false
						break
					}
				}
			}

			if valid {
				instructions += patLen
				break outerLoop
			}
		}
	}

	return instructions
}
