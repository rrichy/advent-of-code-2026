package main

import (
	"log"
	"strconv"
	"strings"
	"time"

	"github.com/rrichy/advent-of-code-2026/utils"
)

type Button struct {
	a  int
	b  int
	op string
}

func (b *Button) operate(value int) int {
	switch b.op {
	case "*":
		return value * b.a
	case "/":
		return value / b.a
	case "o":
		i := strconv.FormatInt(int64(value), 8)
		return utils.MustAtoi(i)
	case "b":
		return value / 10
	case "a":
		return value*10 + b.a
	default:
		s := strings.ReplaceAll(strconv.Itoa(value), strconv.Itoa(b.a), strconv.Itoa(b.b))
		return utils.MustAtoi(s)
	}
}

func Part1(input string) int {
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

	// The number of combinations for pressing 3 buttons is len(buttons)^3
	distinct := make(map[int]bool, 0)
	for _, btn := range buttons {
		value := btn.operate(0)
		for _, btn := range buttons {
			value := btn.operate(value)
			for _, btn := range buttons {
				value := btn.operate(value)
				distinct[value] = true
			}
		}
	}

	total := 0
	for k := range distinct {
		total += k
	}

	return total
}
