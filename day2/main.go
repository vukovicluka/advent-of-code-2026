package main

import (
	"advent-of-code-2026/utils"
	"log"
	"strings"
)

func main() {
	inputs, err := utils.ReadLines("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	program := inputs[0]
	pattern := "roygbv"
	patternRepeated := strings.Repeat(pattern, len(program) * 2)

	distance := 0
	for i, ch := range program {
		counter := 0
		for j, pch := range patternRepeated {
			if i == 0 && j == 0 && ch == pch {
				continue
			} 

			if ch == pch {
				// println("Match found", i, j)
				if i == 0 {
					counter = j
				} else {
					counter = j + 1
				}
				patternRepeated = patternRepeated[j+1:]
				break
			}
		}
		// println("Distance from start:", counter)
		distance += counter
	}
	println("Total distance:", distance)
}