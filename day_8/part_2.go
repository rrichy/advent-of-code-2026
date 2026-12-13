package main

import (
	"log"
	"strings"
	"time"

	"github.com/rrichy/advent-of-code-2026/utils"
)

func Part2(input string) string {
	defer func(t time.Time) {
		log.Println("time", time.Since(t))
	}(time.Now())

	splits := strings.Split(strings.ReplaceAll(input, "\n", " "), " ")
	seed, start, length := splits[1], utils.MustAtoi(splits[4]), utils.MustAtoi(splits[7])
	start += 100_000_000_000_000

	var pass strings.Builder
	for i := range length {
		pass.WriteString(getItem(seed, start+i-1))
	}

	return pass.String()
}

// Get the depth and the first index of the depth
// where index i is bounded
func getDepth(seed string, i int) (int, int) {
	for j := 0; ; j++ {
		size := len(seed) + j*(j+1)/2

		if size > i {
			return j, size - j
		}
	}
}

func getItem(seed string, i int) string {
	if i < len(seed) {
		return seed[i : i+1]
	}
	depth, dInit := getDepth(seed, i)
	nth := i - dInit
	chunkInitIdx := depth - 1
	chunkFinalIdx := chunkInitIdx + depth - 1
	origin := chunkFinalIdx - nth
	return getItem(seed, origin)
}

/*
*
* abcde
* a
* cb
* edc
* caed - 1 . 13th item , a i=12, 2nd item of the current depth,
* 					 depth 4, get index of origin chunk = current depth -1,
* 					 origini is calculated by originchunk + (depth as the size) - nth of the prev depth
* ebcae
* cdebca
* accdebc
* deaccdeb
* bedeaccde
* acbedeaccd
* ceacbedeacc
*
* 0
* 21
* 432
* 2043
* 41204
* 234120
* 0223412
* 34022341
* 143402234
* 0214340223
* 24021434022
*
*
*
 */
