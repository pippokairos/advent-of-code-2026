package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	multiple := 0
	var fullString strings.Builder
	for scanner.Scan() {
		barcode := scanner.Text()
		multiple += minInstructions(barcode)
		fullString.WriteString(barcode)

		if scanner.Err() != nil {
			log.Fatal(scanner.Err())
		}
	}

	single := minInstructions(fullString.String())

	fmt.Println("Minimum instructions with multiple barcodes:", multiple)
	fmt.Println("Minimum instructions with a single barcode:", single)
}

func minInstructions(barcode string) int {
	for i := range len(barcode) {
		candidate := barcode[:i+1]

		if isValidSequence(candidate, barcode) {
			return i + 1
		}
	}

	return len(barcode)
}

func isValidSequence(sequence, barcode string) bool {
	lSeq := len(sequence)
	lBarcode := len(barcode)

	for i := 0; i < lBarcode; i += lSeq {
		limit := min(i+lSeq, lBarcode)
		substring := barcode[i:limit]
		lSubstring := len(substring)

		for j := range min(lSeq, lSubstring) {
			seqChar := string(sequence[j])
			substringChar := string(substring[j])

			// Any seqChar fits
			if substringChar == "?" {
				continue
			}

			// Exact match
			if seqChar == substringChar {
				continue
			}

			// Accept the sequence, but set the char as the one in the substring
			if seqChar == "?" {
				sequence = sequence[:j] + substringChar + sequence[j+1:]
				continue
			}

			return false
		}
	}

	return true
}
