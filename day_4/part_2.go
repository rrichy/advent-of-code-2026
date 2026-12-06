package main

import (
	"log"
	"strings"
	"time"
)

func Part2(input string) int {
	defer func(t time.Time) {
		log.Println("time", time.Since(t))
	}(time.Now())

	input = strings.TrimSpace(input)

	code := strings.ReplaceAll(input, "\n", "")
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
			return patLen
		}
	}

	return 0
}
