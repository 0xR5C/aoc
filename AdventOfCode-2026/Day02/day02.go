package main

import (
	"aoc/utils"
	"flag"
	"fmt"
	"os"
	"strings"
)

var path = map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}

func main() {
	fmt.Println("Day01")
	// inputTxt := "test-input.txt"
	inputTxt := "input.txt"
	dat, err := os.ReadFile(inputTxt)
	utils.Check(err)
	input := string(dat[:])
	lines := strings.Split(input, "\n")
	if lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}

	partPtr := flag.Int("part", 0, "Choose part to run")
	flag.Parse()

	if *partPtr == 1 {
		part1(lines)
	} else if *partPtr == 2 {
		part2(lines)
	} else {
		part1(lines)
		part2(lines)
	}
}

func part1(input []string) {
	fmt.Print("Part1 ")

	distance := 0
	curr := 'r'

	for _, line := range input {
		for _, c := range line {
			distance += next_waypoint_distance(curr, c)
			curr = c
		}
	}

	fmt.Println("Distance is", distance)
}

func part2(input []string) {
	fmt.Print("Part2 ")

	counter := make(map[rune]int)
	distance := 0

	for _, line := range input {
		for _, c := range line {
			counter[c]++
		}
	}

	path_array := []rune{'r', 'v', 'b', 'g', 'y', 'o'}
	var prev rune

	for _, c := range path_array {
		if c == 'r' {
			prev = c
			distance += counter[c] * 6
		} else if counter[c] > 0 {
			distance += next_waypoint_distance(prev, c)
			distance += (counter[c] - 1) * 6
			prev = c
		}
	}

	fmt.Println("Distance is", distance)

}

func next_waypoint_distance(current rune, next rune) int {
	dist := path[next] - path[current]
	if dist <= 0 {
		dist += 6
	}
	return dist
}
