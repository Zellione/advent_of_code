package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

func main() {
	numbers := make(map[int]int)

	file, err := os.Open("day01_input.txt")
	if err != nil {
		log.Fatal(err)
	}

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		num, err := strconv.Atoi(line)
		if err != nil {
			log.Fatal(err)
		}

		_, exists := numbers[num]
		if !exists {
			numbers[num] = 1
		}
		if exists {
			numbers[num] = numbers[num] + 1
		}
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	type kv struct {
		Key   int
		Value int
	}
	pairs := make([]kv, 0, len(numbers))
	for k, v := range numbers {
		pairs = append(pairs, kv{k, v})
	}

	slices.SortFunc(pairs, func(a, b kv) int {
		return a.Value - b.Value
	})

	product := 1
	for _, pair := range pairs[:3] {
		fmt.Println("number: ", pair.Key, " Count: ", pair.Value)

		product = product * pair.Key
	}

	fmt.Println("Calculated product: ", product)
}
