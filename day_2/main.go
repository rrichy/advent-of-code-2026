package main

import (
	_ "embed"
	"log"
	"strings"
)

//go:embed input
var input string

func main() {
	tests := []struct {
		fileName string
		want1    int
		want2    int
	}{
		{"vrvbvg", 21, 33},
		{"groovyyoyo", 37, 55},
		{"roygbvroygbvroygbv", 23, 103},
		{strings.TrimSpace(input), 3527, 5851},
	}

	log.Println("========== Part 1 Tests ==========")
	for _, test := range tests {
		got := Part1(test.fileName)
		if got != test.want1 {
			log.Fatalf("Failed Test %s\n\tGot %d, Want %d\n", test.fileName, got, test.want1)
		}
		log.Printf("Got: %d\n", got)
	}

	log.Println("========== Part 2 Tests ==========")
	for _, test := range tests {
		got := Part2(test.fileName)
		if got != test.want2 {
			log.Fatalf("Failed Test %s\n\tGot %d, Want %d\n", test.fileName, got, test.want2)
			continue
		}
		log.Printf("Got: %d\n", got)
	}
}
