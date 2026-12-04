package main

import (
	_ "embed"
	"log"
)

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
		{sample, 186276, 193050},
		{input, 125968030, 40129375},
	}

	log.Println("========== Part 1 Tests ==========")
	for _, test := range tests {
		got := Part1(test.fileName)
		if got != test.want1 {
			log.Fatalf("Failed Test: \n%s\n\tGot %d, Want %d\n", test.fileName, got, test.want1)
		}
		log.Printf("Got: %d\n", got)
	}

	log.Println("========== Part 2 Tests ==========")
	for _, test := range tests {
		got := Part2(test.fileName)
		if got != test.want2 {
			log.Fatalf("Failed Test: \n%s\n\tGot %d, Want %d\n", test.fileName, got, test.want2)
			continue
		}
		log.Printf("Got: %d\n", got)
	}
}
