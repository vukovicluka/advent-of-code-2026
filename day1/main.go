package main

import (
	"advent-of-code-2026/utils"
	"cmp"
	"fmt"
	"log"
	"maps"
	"slices"
	"strconv"
)

func main() {
	lines, err := utils.ReadLines("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	counts := make(map[string]int)

	for _, line := range lines {
		counts[line]++
	}

	sorted := slices.SortedFunc(maps.Keys(counts), func(a,b string) int {
		return cmp.Compare(counts[a], counts[b])
	})

	top3 := sorted[:min(3, len(sorted))]

	multipliedCount := 1
	for _, count := range top3 {
		number, err := strconv.Atoi(count)
		if err != nil {
			log.Fatal(err)
		}
		multipliedCount *= number
	}
	fmt.Println("Multiplied count:", multipliedCount)
}