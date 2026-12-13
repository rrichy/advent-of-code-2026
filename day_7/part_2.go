package main

import (
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/rrichy/advent-of-code-2026/utils"
)

func Part2(input string) string {
	defer func(t time.Time) {
		log.Println("time", time.Since(t))
	}(time.Now())

	// index 0 is where c is
	eqsX := make([][]float32, 0)
	eqsY := make([][]float32, 0)
	colMapper := make(map[string]int) // 1 base, to allow 0 as none
	for line := range strings.SplitSeq(input, "\n") {
		splitted := strings.Split(line, " ")
		loc := splitted[0]

		// 0, 1, 2, 3
		// "F is at 9960,13817" +
		switch splitted[2] {
		case "at":
			split := strings.Split(splitted[3], ",")
			x := utils.MustAtof(split[0])
			y := utils.MustAtof(split[1])

			col := colMapper[loc]
			if col == 0 {
				col = len(colMapper) + 1
				colMapper[loc] = col
			}

			xs, ys := make([]float32, len(colMapper)+1), make([]float32, len(colMapper)+1)
			xs[0], xs[col] = x, 1
			ys[0], ys[col] = y, 1

			eqsX = append(eqsX, xs)
			eqsY = append(eqsY, ys)
			// 0, 1, 2, 3, 4, 5
			// "D is between E and B",
		case "between":
			p1 := splitted[3]
			p2 := splitted[5]

			col0 := colMapper[loc]
			if col0 == 0 {
				col0 = len(colMapper) + 1
				colMapper[loc] = col0
			}
			col1 := colMapper[p1]
			if col1 == 0 {
				col1 = len(colMapper) + 1
				colMapper[p1] = col1
			}
			col2 := colMapper[p2]
			if col2 == 0 {
				col2 = len(colMapper) + 1
				colMapper[p2] = col2
			}

			xs, ys := make([]float32, len(colMapper)+1), make([]float32, len(colMapper)+1)
			xs[col0], xs[col1], xs[col2] = 2, -1, -1
			ys[col0], ys[col1], ys[col2] = 2, -1, -1

			eqsX = append(eqsX, xs)
			eqsY = append(eqsY, ys)
			// 0, 1, 2, 3, 4
			// "B is +17,-161 from A" +
		default:
			split := strings.Split(splitted[2], ",")
			dx := utils.MustAtof(split[0])
			dy := utils.MustAtof(split[1])
			p1 := splitted[4]

			col0 := colMapper[loc]
			if col0 == 0 {
				col0 = len(colMapper) + 1
				colMapper[loc] = col0
			}
			col1 := colMapper[p1]
			if col1 == 0 {
				col1 = len(colMapper) + 1
				colMapper[p1] = col1
			}

			xs, ys := make([]float32, len(colMapper)+1), make([]float32, len(colMapper)+1)
			xs[0], xs[col0], xs[col1] = dx, 1, -1
			ys[0], ys[col0], ys[col1] = dy, 1, -1

			eqsX = append(eqsX, xs)
			eqsY = append(eqsY, ys)
		}
	}

	variablesCount := 0 // including the constant at index 0
	for _, eq := range eqsX {
		if count := len(eq); count > variablesCount {
			variablesCount = count
		}
	}

	for i := range eqsX {
		if length := len(eqsX[i]); length < variablesCount {
			eqsX[i] = append(eqsX[i], make([]float32, variablesCount-length)...)
		}
		if length := len(eqsY[i]); length < variablesCount {
			eqsY[i] = append(eqsY[i], make([]float32, variablesCount-length)...)
		}
	}

	variables := make([]string, variablesCount)
	for k := range colMapper {
		variables[colMapper[k]] = k
	}

	formRowEchelon(eqsX)
	reduceRowEchelon(eqsX)

	formRowEchelon(eqsY)
	reduceRowEchelon(eqsY)

	// x, y := getCoordinates2(instructions, "X")
	var x, y float32
	colIdx := colMapper["X"]
	for i := range eqsX {
		if pivot, pIdx := getPivot(eqsX[i]); pivot == 1 && pIdx == colIdx {
			x = eqsX[i][0]
			break
		}
	}

	for i := range eqsY {
		if pivot, pIdx := getPivot(eqsY[i]); pivot == 1 && pIdx == colIdx {
			y = eqsY[i][0]
			break
		}
	}

	return fmt.Sprintf("%.0f,%.0f", x, y)
}

func reduceRowEchelon(eqs [][]float32) {
	for i := len(eqs) - 1; i > 0; i-- {
		pivot, pIdx := getPivot(eqs[i])
		if pIdx > 0 {
			eqs[i] = rowSoloOp(eqs[i], 1, pivot)
		}

		for j := i - 1; j >= 0; j-- {
			if eqs[j][pIdx] == 0 {
				continue
			}

			eqs[j] = rowOperation(eqs[j], eqs[i], eqs[j][pIdx], eqs[i][pIdx])
		}
	}
}

func formRowEchelon(eqs [][]float32) {
	for i := range eqs {
		pIdx := len(eqs[i])

		// Find an equation who has the least pIdx and swap it to the index i
		for j := i; j < len(eqs); j++ {
			if _, index := getPivot(eqs[j]); index < pIdx {
				pIdx = index
				eqs[i], eqs[j] = eqs[j], eqs[i]
			}
		}

		// Then eliminate everything at its bottom
		for j := i + 1; j < len(eqs); j++ {
			if eqs[j][pIdx] == 0 {
				continue
			}

			eqs[j] = rowOperation(eqs[j], eqs[i], eqs[j][pIdx], eqs[i][pIdx])
		}
	}
}

// index 0 should be the constant, c
func getPivot(eq []float32) (float32, int) {
	for i := 1; i < len(eq); i++ {
		if eq[i] != 0 {
			return eq[i], i
		}
	}

	return 0, -1
}

func rowOperation[T float32](eq1, eq2 []T, f1, f2 T) []T {
	eq := make([]T, len(eq1))
	for i := range eq1 {
		eq[i] = eq1[i] - (eq2[i]*f1)/f2
	}
	return eq
}

func rowSoloOp[T float32](eq1 []T, f1, f2 T) []T {
	eq := make([]T, len(eq1))
	for i := range eq1 {
		eq[i] = (eq1[i] * f1) / f2
	}
	return eq
}
