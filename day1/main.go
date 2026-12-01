package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	idToCount := make(map[int]int)
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		line := scanner.Text()
		id, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}

		idToCount[id]++

		if scanner.Err() != nil {
			log.Fatal(scanner.Err())
		}
	}

	idCount := make([][2]int, 0, len(idToCount))
	for id, count := range idToCount {
		idCount = append(idCount, [2]int{id, count})
	}

	sort.Slice(idCount, func(i, j int) bool {
		return idCount[i][1] > idCount[j][1]
	})

	mostFreqProd := 1
	for i := 0; i < 3 && i < len(idCount); i++ {
		mostFreqProd *= idCount[i][0]
	}

	leastFreqProd := 1
	for i := len(idCount) - 1; i >= len(idCount)-3 && i >= 0; i-- {
		leastFreqProd *= idCount[i][0]
	}

	fmt.Println("Product of the three most frequent IDs:", mostFreqProd)
	fmt.Println("Product of the three least frequent IDs:", leastFreqProd)
}
