package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type grid [][]bool

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	g := newGrid(file)
	n := squares(g)
	fmt.Println("Total squares:", n)
}

func squares(g grid) int {
	size := len(g[0])
	res := 0
	for row := range size {
		for col := range size {
			c1 := g[row][col]
			if c1 {
				res += squaresFrom(g, row, col)
			}
		}
	}

	return res
}

func squaresFrom(g grid, r, c int) int {
	size := len(g[0])
	res := 0
	if r == size-1 || c == size-1 {
		return 0
	}

	for row := r; row < size; row++ {
		for col := c + 1; col < size; col++ {
			c2 := g[row][col]
			if !c2 || (row == r && col == c) {
				continue
			}

			rShift := col - c
			dShift := row - r
			if row+rShift < size && col-dShift >= 0 && r+rShift < size && c-dShift >= 0 &&
				g[row+rShift][col-dShift] && g[r+rShift][c-dShift] {
				res++
			}
		}
	}

	return res
}

func newGrid(file *os.File) grid {
	var g grid
	var size int

	scanner := bufio.NewScanner(file)
	i := 0
	eof := false
	for !eof {
		scanner.Scan()
		row := scanner.Text()
		if row == "" {
			eof = true
			continue
		}

		if i == 0 {
			size = len(row)
			g = make([][]bool, size)
		}

		g[i] = make([]bool, size)
		for j := range size {
			g[i][j] = row[j] == '#'
		}

		i++
	}

	if scanner.Err() != nil {
		log.Fatal(scanner.Err())
	}

	return g
}
