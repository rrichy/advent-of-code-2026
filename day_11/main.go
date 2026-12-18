package main

import (
	_ "embed"
	"log"
	"strings"

	"github.com/rrichy/advent-of-code-2026/utils"
)

type (
	Condition int
	Operation int
)

const (
	ConditionNone Condition = iota
	ConditionLt
	ConditionGt
)

const (
	OperationAdd Operation = iota
	OperationSubtract
)

type Interval struct {
	lo, hi int
}

//go:embed input
var input string

//go:embed sample
var sample string

func main() {
	tests := []struct {
		fileName string
		want1    int
		want2    int
	}{
		{sample, 3545, 40},
		{input, 6410713, 135989496682838},
	}

	log.Println("========== Part 1 Tests ==========")
	for _, test := range tests {
		got := Part1(strings.TrimSpace(test.fileName))
		if got != test.want1 {
			log.Fatalf("Failed Test:\n%s\n\tGot %d, Want %d\n", test.fileName, got, test.want1)
		}
		log.Printf("Got: %d\n", got)
	}

	log.Println("========== Part 2 Tests ==========")
	for _, test := range tests {
		got := Part2(strings.TrimSpace(test.fileName))
		if got != test.want2 {
			log.Fatalf("Failed Test:\n%s\n\tGot %d, Want %d\n", test.fileName, got, test.want2)
			continue
		}
		log.Printf("Got: %d\n", got)
	}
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
