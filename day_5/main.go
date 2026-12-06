package main

import (
	_ "embed"
	"log"
)

//go:embed input
var input string

func main() {
	tests := []struct {
		fileName string
		want1    int
		want2    int
	}{
		{"[9] [*9] [/2] [1->9] [oct] [bksp]", 4268, 35332647},
		{input, 17925, 41404222},
	}

	log.Println("========== Part 1 Tests ==========")
	for _, test := range tests {
		got := Part1(test.fileName)
		if got != test.want1 {
			log.Fatalf("Failed Test:\n%s\n\tGot %d, Want %d\n", test.fileName, got, test.want1)
		}
		log.Printf("Got: %d\n", got)
	}

	log.Println("========== Part 2 Tests ==========")
	for _, test := range tests {
		got := Part2(test.fileName)
		if got != test.want2 {
			log.Fatalf("Failed Test:\n%s\n\tGot %d, Want %d\n", test.fileName, got, test.want2)
			continue
		}
		log.Printf("Got: %d\n", got)
	}
}
