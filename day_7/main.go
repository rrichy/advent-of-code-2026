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
		// {
		// 	"A is at 10606,13707\n" +
		// 		"B is +17,-161 from A\n" +
		// 		"C is -91,+60 from D\n" +
		// 		"E is at 10379,13888\n" +
		// 		"G is +0,-0 from H\n" +
		// 		"SHOVEL is between F and C\n" +
		// 		"F is at 9960,13817\n" +
		// 		"D is between E and B",
		// 	"10185,13797",
		// 	"0,0",
		// },
		{input, "19621,15815", "18190,0"},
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
		// if got != test.want2 {
		// 	log.Fatalf("Failed Test:\n%s\n\tGot %s, Want %s\n", test.fileName, got, test.want2)
		// 	continue
		// }
		log.Printf("Got: %s\n", got)
	}
}
