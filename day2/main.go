package main

import (
	"fmt"
	"log"
	"os"
)

func main() {
	positions := map[byte]int{
		'r': 0,
		'o': 1,
		'y': 2,
		'g': 3,
		'b': 4,
		'v': 5,
	}

	input, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	totalSteps := 0
	for i := range input {
		if i > len(input)-1 || input[i] == 10 { // EOF or newline
			break
		}

		var from, to byte
		if i == 0 {
			from = 'r'
		} else {
			from = input[i-1]
		}
		to = input[i]

		totalSteps += steps(positions, from, to)
	}

	fmt.Println("Total steps:", totalSteps)
	fmt.Println("Furthest:", furthest(positions, input))
}

func steps(positions map[byte]int, from, to byte) int {
	steps := positions[to] - positions[from]
	if steps <= 0 {
		steps += len(positions)
	}

	return steps
}

func swap(input []byte, i, j int) {
	c := input[i]
	input[i] = input[j]
	input[j] = c
}

func furthest(positions map[byte]int, input []byte) int {
	res := 0
	for i := range input {
		if i == 0 {
			if input[0] == 'r' {
				continue
			}

			for j := i; j < len(input); j++ {
				if input[j] == 'r' {
					swap(input, i, j)
				}
			}

			continue
		}

		from := input[i-1]
		maxSteps := 0

		for j := i; j < len(input); j++ {
			s := steps(positions, from, input[j])
			if s > maxSteps {
				maxSteps = s
				swap(input, i, j)
			}
		}

		res += maxSteps
	}

	return res
}
