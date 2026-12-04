package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strings"
)

func load_program() []string {
	file, err := os.Open("day02_input.txt")
	if err != nil {
		log.Fatal(err)
	}

	line := ""
	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line = scanner.Text()
	}

	if err := scanner.Err(); err != nil {
		log.Fatal(err)
	}

	return strings.Split(line, "")
}

func advance(cur_pos int, max_len int) int {
	new_pos := cur_pos + 1
	if new_pos >= max_len {
		return 0
	}

	return new_pos
}

func step_back(cur_pos int, max_len int) int {
	new_pos := cur_pos - 1
	if new_pos < 0 {
		return max_len - 1
	}

	return new_pos
}

func find_next_checkpoint(cur_checkpoint int, program []string, checkpoints []string) (int, int) {
	for range checkpoints[1:] {
		for index, value := range program {
			if value == checkpoints[cur_checkpoint] {
				return index, cur_checkpoint
			}
		}

		cur_checkpoint = step_back(cur_checkpoint, len(checkpoints))
	}

	return -1, cur_checkpoint
}

func walk_distance(start int, end string, checkpoints []string) int {
	current := start + 1
	if current == len(checkpoints) {
		current = 0
	}
	distance := 1
	for checkpoints[current] != end {
		distance += 1
		current = advance(current, len(checkpoints))
	}

	return distance
}

func removeIndex(s []string, index int) []string {
	return append(s[:index], s[index+1:]...)
}

func main() {
	checkpoints := "roygbv"
	checkpoints_order := strings.Split(checkpoints, "")
	cur_pos := 0

	program := load_program()

	distance := 0
	for len(program) > 0 {
		next_checkpoint, next_pos := find_next_checkpoint(cur_pos, program, checkpoints_order)
		distance += walk_distance(cur_pos, program[next_checkpoint], checkpoints_order)

		program = removeIndex(program, next_checkpoint)
		cur_pos = next_pos
	}

	fmt.Println("Distance traveled: ", distance)
}
