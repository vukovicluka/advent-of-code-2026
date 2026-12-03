package main

import (
	"advent-of-code-2026/utils"
	"fmt"
	"log"
)

func main() {
	grid, err := utils.ReadGrid("input.txt")
	if err != nil {
		log.Fatal("Error reading input file: ", err)
	}

	count := 0
	for i := range grid {
		for c1 := range grid[i] {
			if grid[i][c1] != '#' {
				continue
			}
			for c2 := c1 + 1; c2 < len(grid[i]); c2++ {
				if grid[i][c2] != '#' {
					continue
				}
				side := c2 - c1
				bottom := i + side
				if bottom < len(grid) && grid[bottom][c1] == '#' && grid[bottom][c2] == '#' {
					count++
				}
			}
		}
	}

	fmt.Println("Total squares:", count)
}