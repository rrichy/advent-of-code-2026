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

	acc := 2026
	for line := range strings.SplitSeq(input, "\n") {
		x, y, op, cond := parseLine(line)

		item := acc + x
		if op == OperationSubtract {
			item = x - acc
		}

		if cond == ConditionNone || ((cond == ConditionGt && acc > y) || (cond == ConditionLt && acc < y)) {
			acc = item
		}
	}

	return acc
}
