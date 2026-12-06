package main

import (
	"log"
	"strings"
	"time"

	"github.com/rrichy/advent-of-code-2026/utils"
)

func operate2(buttons []Button, value int) []int {
	values := make([]int, 0)
	for _, btn := range buttons {
		value := btn.operate(value)
		if value <= 9999 {
			values = append(values, value)
		}
	}
	return values
}

func operate3(distinct map[int]bool, buttons []Button, val int) {
	for _, value := range operate2(buttons, val) {
		if distinct[value] {
			continue
		}

		distinct[value] = true
		operate3(distinct, buttons, value)
	}
}

func Part2(input string) int {
	defer func(t time.Time) {
		log.Println("time", time.Since(t))
	}(time.Now())

	input = strings.TrimSpace(input)

	buttons := make([]Button, 0)

	for btn := range strings.SplitSeq(input, " ") {
		btn = strings.ReplaceAll(btn, "[", "")
		btn = strings.ReplaceAll(btn, "]", "")

		op := btn[:1]

		switch op {
		case "*", "/":
			a := utils.MustAtoi(btn[1:])
			buttons = append(buttons, Button{a, 0, op})
		case "o", "b":
			buttons = append(buttons, Button{0, 0, op})
		default:
			a := utils.MustAtoi(op)
			if len(btn) == 4 {
				b := utils.MustAtoi(btn[3:])
				// r - replace
				buttons = append(buttons, Button{a, b, "r"})
			} else {
				// a - append
				buttons = append(buttons, Button{a, 0, "a"})
			}
		}
	}

	distinct := make(map[int]bool, 0)

	operate3(distinct, buttons, 0)

	total := 0
	for k := range distinct {
		total += k
	}

	return total
}
