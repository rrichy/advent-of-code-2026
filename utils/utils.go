// Package utils
package utils

import (
	"log"
	"strconv"
)

func MustAtoi(s string) int {
	i, err := strconv.Atoi(s)
	if err != nil {
		log.Fatal(err)
	}

	return i
}

func MustAtof(s string) float32 {
	return float32(MustAtoi(s))
}

// SliceGet safe access to slice items
func SliceGet[T any](slice []T, index int) T {
	var ret T
	if index < 0 || index >= len(slice) {
		return ret
	}
	return slice[index]
}
