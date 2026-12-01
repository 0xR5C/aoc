package main

import (
	"aoc/utils"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type rangeEntry struct {
	start int
	end   int
}

func main() {
	fmt.Println("Day04")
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

	var rangeList []rangeEntry
	secondList := false
	count := 0

	for _, val := range input {
		if val == "" {
			secondList = true
			continue
		}
		if !secondList {
			// add range
			nums := strings.Split(val, "-")
			num1, err := strconv.Atoi(nums[0])
			utils.Check(err)
			num2, err := strconv.Atoi(nums[1])
			utils.Check(err)
			rangeList = append(rangeList, rangeEntry{num1, num2})
		} else {
			// search ingredient in range list
			num, err := strconv.Atoi(val)
			utils.Check(err)
			if searchInRangeList(rangeList, num) {
				count += 1
			}
		}
	}
	fmt.Println("The number of fresh ingedients is", count)
}

func part2(input []string) {
	fmt.Print("Part2 ")

	var uniqueRangeList []rangeEntry
	secondList := false

	for _, val := range input {
		if val == "" {
			secondList = true
			continue
		}
		if !secondList {
			// add range
			nums := strings.Split(val, "-")
			num1, err := strconv.Atoi(nums[0])
			utils.Check(err)
			num2, err := strconv.Atoi(nums[1])
			utils.Check(err)

		}
	}

}

func searchInRangeList(rangeList []rangeEntry, num int) bool {
	for _, val := range rangeList {
		if val.start <= num && val.end >= num {
			return true
		}
	}
	return false
}
