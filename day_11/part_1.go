package main

import (
	"log"
	"strings"
	"time"

	"github.com/rrichy/advent-of-code-2026/utils"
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

func parseLine(line string) (int, int, Operation, Condition) {
	token := strings.Split(line, " ")
	x, y := 0, 0
	condition := ConditionNone
	operation := OperationAdd

	if token[2] == "acc" {
		x = utils.MustAtoi(token[4])
	}

	if token[4] == "acc" {
		x = utils.MustAtoi(token[2])
		operation = OperationSubtract
	}

	if len(token) != 5 {
		if token[7] == ">" {
			condition = ConditionGt
		} else {
			condition = ConditionLt
		}

		y = utils.MustAtoi(token[8])
	}

	return x, y, operation, condition
}
