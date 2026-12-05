package main

import (
	"log"
	"strings"
	"time"
)

const colors = "roygbv"

func getColorCombinations(cache map[int][]string, n int) []string {
	if cache[n] != nil {
		return cache[n]
	}

	combinations := make([]string, 0)
	if n == 0 {
		return combinations
	}

	m := make(map[rune]int)
	for i, r := range colors {
		m[r] = i
	}

	for _, combination := range getColorCombinations(cache, n-1) {
		for _, ch := range colors {
			combinations = append(combinations, combination+string(ch))
		}
	}

	cache[n] = combinations

	return combinations
}

func patternMatch(pattern, code string) bool {
	for codePtr, patternPtr := 0, 0; codePtr < len(code); codePtr++ {
		if code[codePtr] != pattern[patternPtr] && code[codePtr] != '?' {
			return false
		}
		patternPtr = (patternPtr + 1) % len(pattern)
	}

	return true
}

func Part1(input string) int {
	defer func(t time.Time) {
		log.Println("time", time.Since(t))
	}(time.Now())

	input = strings.TrimSpace(input)

	cache := map[int][]string{
		1: {"r", "o", "y", "g", "b", "v"},
	}

	instructions := 0
	for code := range strings.SplitSeq(input, "\n") {
	outerLoop:
		for patternLen := 1; patternLen <= len(code); patternLen++ {
			template := []rune(code[:patternLen])
			patterns := make([]string, 0)

			illegalCount := strings.Count(string(template), "?")
			if illegalCount > 0 {
				combinations := getColorCombinations(cache, illegalCount)
				for _, combination := range combinations {
					comb := combination
					pattern := make([]rune, len(template))
					copy(pattern, template)
					for j, ch := range template {
						if ch == '?' {
							pattern[j] = rune(comb[0])
							if len(comb) > 1 {
								comb = comb[1:]
							}
						}
					}
					patterns = append(patterns, string(pattern))
				}
			} else {
				patterns = append(patterns, string(template))
			}

			for _, pattern := range patterns {
				if patternMatch(pattern, code) {
					instructions += patternLen
					break outerLoop
				}
			}
		}
	}

	return instructions
}
