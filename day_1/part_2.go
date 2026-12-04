package main

import (
	"cmp"
	"log"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
)

func Part2(input string) int {
	defer func(t time.Time) {
		log.Println("time", time.Since(t))
	}(time.Now())

	m := make(map[int]int)

	for digit := range strings.SplitSeq(input, "\n") {
		if digit == "" {
			continue
		}

		id, _ := strconv.Atoi(digit)
		m[id] += m[id] + 1
	}

	sorted := slices.Collect(maps.Keys(m))
	slices.SortFunc(sorted, func(a, b int) int {
		return cmp.Compare(m[a], m[b])
	})

	product := 1
	for _, id := range sorted[:3] {
		product *= id
	}

	return product
}
