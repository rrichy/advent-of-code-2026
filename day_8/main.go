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
		want1    string
		want2    string
	}{
		{
			"Seed: abcde\n" +
				"Password start: 60\n" +
				"Password length: 8", "dceacbed", "edebcaac",
		},
		{input, "vvbgdvckbqrdkvcq", "cqrkdgbvdgbvcqqb"},
	}

	log.Println("========== Part 1 Tests ==========")
	for _, test := range tests {
		got := Part1(strings.TrimSpace(test.fileName))
		if got != test.want1 {
			log.Fatalf("Failed Test:\n%s\n\tGot %s, Want %s\n", test.fileName, got, test.want1)
		}
		log.Printf("Got: %s\n", got)
	}

	log.Println("========== Part 2 Tests ==========")
	for _, test := range tests {
		got := Part2(strings.TrimSpace(test.fileName))
		if got != test.want2 {
			log.Fatalf("Failed Test:\n%s\n\tGot %s, Want %s\n", test.fileName, got, test.want2)
			continue
		}
		log.Printf("Got: %s\n", got)
	}
}
