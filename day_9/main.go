package main

import (
	_ "embed"
	"log"
	"strings"
)

//go:embed input
var input string

//go:embed sample
var sample string

//go:embed sample1
var sample1 string

func main() {
	tests := []struct {
		fileName string
		want1    int
		want2    int
	}{
		{sample, 290521, 662985},
		{sample1, 1853455, 2663193},
		{input, 7906715229, 8701865606},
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
