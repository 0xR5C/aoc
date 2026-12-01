package main

import (
	"aoc/utils"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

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

	counts := make(map[string]int)

	for _, val := range input {
		counts[val]++
	}

	max1, max2, max3 := 0, 0, 0
	var max1_i, max2_i, max3_i string

	for i, val := range counts {
		if val > max1 {
			// update numbers
			max3 = max2
			max2 = max1
			max1 = val

			// update ids
			max3_i = max2_i
			max2_i = max1_i
			max1_i = i
		} else if val > max2 {
			// update numbers
			max3 = max2
			max2 = val

			// update ids
			max3_i = max2_i
			max2_i = i
		} else if val > max3 {
			// update numbers
			max3 = val

			// update ids
			max3_i = i
		}
	}

	max1_n, err := strconv.Atoi(max1_i)
	utils.Check(err)
	max2_n, err := strconv.Atoi(max2_i)
	utils.Check(err)
	max3_n, err := strconv.Atoi(max3_i)
	utils.Check(err)

	fmt.Print("The numbers multiplied are: ", max1_n*max2_n*max3_n, "\n")

}

func part2(input []string) {
	fmt.Print("Part2 ")

	counts := make(map[string]int)

	for _, val := range input {
		counts[val]++
	}

	min1, min2, min3 := -1, -1, -1
	var min1_i, min2_i, min3_i string

	for i, val := range counts {
		if val < min1 || min1 < 0 {
			// update numbers
			min3 = min2
			min2 = min1
			min1 = val

			// update ids
			min3_i = min2_i
			min2_i = min1_i
			min1_i = i
		} else if val < min2 || min2 < 0 {
			// update numbers
			min3 = min2
			min2 = val

			// update ids
			min3_i = min2_i
			min2_i = i
		} else if val < min3 || min3 < 0 {
			// update numbers
			min3 = val

			// update ids
			min3_i = i
		}
	}

	min1_n, err := strconv.Atoi(min1_i)
	utils.Check(err)
	min2_n, err := strconv.Atoi(min2_i)
	utils.Check(err)
	min3_n, err := strconv.Atoi(min3_i)
	utils.Check(err)

	fmt.Print("The numbers multiplied are: ", min1_n*min2_n*min3_n, "\n")

}
