package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/rrichy/advent-of-code-2026/utils"
)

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

func Part2(input string) string {
	defer func(t time.Time) {
		log.Println("time", time.Since(t))
	}(time.Now())

	// index 0 is where c is
	equationsX := make([][]float32, 0)
	equationsY := make([][]float32, 0)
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

			equationsX = append(equationsX, xs)
			equationsY = append(equationsY, ys)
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

			equationsX = append(equationsX, xs)
			equationsY = append(equationsY, ys)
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

			equationsX = append(equationsX, xs)
			equationsY = append(equationsY, ys)
		}
		// fmt.Println(equationsX[len(equationsX)-1])
	}

	variablesCount := 0 // including the constant at index 0
	for _, eq := range equationsX {
		if count := len(eq); count > variablesCount {
			variablesCount = count
		}
	}

	for i := range equationsX {
		if length := len(equationsX[i]); length < variablesCount {
			equationsX[i] = append(equationsX[i], make([]float32, variablesCount-length)...)
		}
		if length := len(equationsY[i]); length < variablesCount {
			equationsY[i] = append(equationsY[i], make([]float32, variablesCount-length)...)
		}
	}

	echelons := make([]string, variablesCount)
	for k := range colMapper {
		echelons[colMapper[k]] = k
	}

	for i := range equationsX {
		pIdx := i + 1
		prefix := make([]float32, i)

		// Find an equation whose pivot is in pivotIdx
		found := false
		for j := i; j < len(equationsX); j++ {
			if slices.Equal(equationsX[j][1:pIdx], prefix) && equationsX[j][pIdx] != 0 {
				equationsX[i], equationsX[j] = equationsX[j], equationsX[i]
				found = true
				break
			}
		}

		// If no pivot exists in pivotIdx in any equations, set pivotIdx
		// to who the first pivot found after pivotIdx
		// in any equations on and after i
		if !found {
			pIdx = variablesCount
			eqIdx := -1
			for j := i; j < len(equationsX); j++ {
				for idx, c := range equationsX[j][1:] {
					if c != 0 {
						if idx+1 < pIdx {
							pIdx = idx + 1
							eqIdx = j
						}
						break
					}
				}
			}

			if eqIdx >= 0 {
				equationsX[i], equationsX[eqIdx] = equationsX[eqIdx], equationsX[i]
				found = true
			}
		}

		if !found {
			continue
		}

		// Then eliminate everything at its bottom
		for j := i + 1; j < len(equationsX); j++ {
			if equationsX[j][pIdx] == 0 {
				continue
			}

			equationsX[j] = rowOperation(equationsX[j], equationsX[i], equationsX[j][pIdx], equationsX[i][pIdx])
		}
	}

	// Forming reduced row echelon form
	for i := len(equationsX) - 1; i > 0; i-- {
		pivot, pIdx := getPivot(equationsX[i])
		if pIdx > 0 {
			equationsX[i] = rowSoloOp(equationsX[i], 1, pivot)
		}

		for j := i - 1; j >= 0; j-- {
			if equationsX[j][pIdx] == 0 {
				continue
			}

			equationsX[j] = rowOperation(equationsX[j], equationsX[i], equationsX[j][pIdx], equationsX[i][pIdx])
		}
	}

	// slices.SortFunc(equationsX, echelonSort)
	// slices.SortFunc(equationsY, echelonSort)

	f := make([]string, 0)
	f = append(f, "i,c"+strings.Join(echelons, ","))
	for index, row := range equationsX {
		j := make([]string, 0)
		j = append(j, strconv.Itoa(index))
		for _, k := range row {
			j = append(j, fmt.Sprintf("%f", k))
		}
		// if swapped[i] {
		// 	j = append(j, "true")
		// } else {
		// 	j = append(j, "false")
		// }
		f = append(f, strings.Join(j, ","))
	}
	data := strings.Join(f, "\n")

	if err := os.WriteFile(filepath.Join(os.TempDir(), "equationsX.csv"), []byte(data), 0o644); err != nil {
		panic(err)
	}

	// Forming the row echelon form
	// for i := 0; i < len(equationsX); i++ {
	// 	eq1 := equationsX[i]
	// 	fmt.Println("fr", i, eq1)
	// 	used := make(map[int]bool, 0)
	// 	used[i] = true
	// 	pivotIdx := i + 1
	// 	for !slices.Equal(eq1[1:pivotIdx+1], append(make([]int, i), 1)) {
	// 		// fmt.Println("her", i, eq1[1:i+1], make([]int, i))
	// 		for echelonIdx := 1; echelonIdx < pivotIdx; echelonIdx++ {
	// 			factor1 := eq1[echelonIdx]
	// 			// fmt.Println(factor1)
	// 			if factor1 == 0 {
	// 				continue
	// 			}
	//
	// 			// fmt.Println("zeroing", echelons[echelonIdx], used, equationsX[2])
	//
	// 			for equationIdx, eq2 := range equationsX {
	// 				// fmt.Println(len(eq2[1:echelonIdx]), echelonIdx-1)
	// 				factor2 := eq2[echelonIdx]
	// 				// slices.Equal(eq2[1:echelonIdx], make([]int, echelonIdx-1))
	// 				if used[equationIdx] || factor2 == 0 || !slices.Equal(eq2[1:echelonIdx], make([]int, echelonIdx-1)) {
	// 					continue
	// 				}
	//
	// 				used[equationIdx] = true
	//
	// 				fmt.Println("eq1", i, eq1)
	// 				fmt.Println("eq2", equationIdx, eq2)
	// 				// fmt.Println("echelonIdx", echelonIdx, echelons[echelonIdx], factor1, factor2)
	//
	// 				eq := make([]int, variablesCount)
	// 				for j := range variablesCount {
	// 					eq[j] = eq1[j] - (eq2[j]*factor1)/factor2
	// 				}
	//
	// 				fmt.Println("result", i, eq)
	// 				if eq[pivotIdx] == -1 {
	// 					for j := range variablesCount {
	// 						eq[j] = eq[j] * -1
	// 					}
	// 				}
	// 				fmt.Println("result", i, eq)
	//
	// 				eq1 = eq
	// 				break
	// 			}
	// 		}
	// 	}
	//
	// 	equationsX[i] = eq1
	// 	fmt.Println("to", i, eq1)
	// }

	// for y, equation := range equationsX {
	//
	// }

	// x, y := getCoordinates2(instructions, "X")
	var x float32
	xIdx := colMapper["X"]
	for i := range equationsX {
		if pivot, pIdx := getPivot(equationsX[i]); pivot == 1 && pIdx == xIdx {
			x = equationsX[i][0]
			break
		}
	}

	return fmt.Sprintf("%.0f,%d", x, 0)
	// return ""
}
