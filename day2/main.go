package main

import (
	"advent-of-code-2026/utils"
	"cmp"
	"fmt"
	"log"
	"slices"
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

	weights := map[rune]int{
		'r': 6,
		'v': 5,
		'b': 4,
		'g': 3,
		'y': 2,
		'o': 1,
	}

	optimized := []rune(program)
	slices.SortFunc(optimized, func(a, b rune) int {
		return cmp.Compare(weights[b], weights[a])
	})

	distance := 0
	for i, ch := range optimized {
		counter := 0
		for j, pch := range patternRepeated {
			if i == 0 && j == 0 && ch == pch {
				continue
			} 
			if ch == pch {
				if i == 0 {
					counter = j
				} else {
					counter = j + 1
				}
				patternRepeated = patternRepeated[j+1:]
				break
			}
		}
		distance += counter
	}
	fmt.Println("Total distance:", distance)
}