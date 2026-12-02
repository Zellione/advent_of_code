package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func load_program() string {
	file, err := os.Open("day02_input.txt")
	if err != nil {
		log.Fatal(err)
	}

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()

		return line
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return ""
}

func advance(cur_pos int, max_len int) int {
	new_pos := cur_pos + 1
	if new_pos >= max_len {
		return 0
	}

	return new_pos
}

func main() {
	checkpoints := "roygbv"
	max_len := len(checkpoints)
	cur_pos := 0
	distance := 0

	program := load_program()

	for _, command := range program {
		traveled := 1
		cur_pos = advance(cur_pos, max_len)
		for rune(checkpoints[cur_pos]) != command {
			traveled += 1
			cur_pos = advance(cur_pos, max_len)
		}

		distance += traveled
	}

	fmt.Println("Distance traveled: ", distance)
}
