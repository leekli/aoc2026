package main

import (
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"
)

// find 6 types of things with id numbers on all the containers (crates, tanks, boxes and bins)
// find what id numbers mean
// elves trying find 3 of the 6 things: contraptions, gizmos, and apparatuses

// part 1...
// find the 3 most common IDs in the list
// once found, * them together to get answer

// part 2...
// find remaining 3 things:thingamabobs, thingamajigs, and screws.
// focus on: thingamajig, thingamabob, or a screw (OR!!!)
// identify 3 least common IDs (reverse of p1)

func main() {
	// Data setup
	rawInput, err := readFileToString("input.txt")

	if err != nil {
		os.Exit(-1)
	}

	// Part 1
	part1Result := Part1(rawInput)

	fmt.Println("Day 1, Part 1 result: ", part1Result)

	// Part 2
	part2Result := Part2(rawInput)

	fmt.Println("Day 1, Part 2 result: ", part2Result)
}

func Part1(input string) int {
	// put input into ConvertInstructionsIntToList
	intList := ConvertInstructionsIntToList(input)
	
	// put into CountIntOccurances
	countOcc := CountIntOccurances(intList)

	// 3x: getHighestCount and delete map entry DeleteMapEntry (put numbers into 3 item array)
	topCounts := []int{}

	for i := 0; i < 3; i++ {
		topCountKey, _ := GetHighestCount(countOcc)

		topCounts = append(topCounts, topCountKey)

		DeleteMapEntry(countOcc, topCountKey)
	}

	// multiply 3 numbers
	result := 1

    for _, num := range topCounts {
        result *= num
    }

	// return result
	return result
}

func Part2(input string) int {
	// put input into ConvertInstructionsIntToList
	intList := ConvertInstructionsIntToList(input)
	
	// put into CountIntOccurances
	countOcc := CountIntOccurances(intList)

	// 3x: getLowestCount and delete map entry DeleteMapEntry (put numbers into 3 item array)
	lowestCounts := []int{}

	for i := 0; i < 3; i++ {
		topCountKey, _ := GetLowestCount(countOcc)

		lowestCounts = append(lowestCounts, topCountKey)

		DeleteMapEntry(countOcc, topCountKey)
	}

	// multiply 3 numbers
	result := 1

    for _, num := range lowestCounts {
        result *= num
    }

	// return result
	return result
}

func readFileToString(filePath string) (string, error) {
	content, err := os.ReadFile(filePath)

	if err != nil {
		return "", err
	}
	
	return string(content), nil
}

func ConvertInstructionsIntToList(input string) []int {
	var intList []int

	if len(input) == 0 || input == "" {
		return intList
	}

	strList := strings.Split(input, "\n")

	for i := 0; i < len(strList); i++ {
		convInt, err := strconv.Atoi(strList[i]);

		if err != nil {
        	panic(err)
    	}

		intList = append(intList, convInt)
	}

	return intList
}

func CountIntOccurances(input []int) map[int]int {
	occCount := make(map[int]int)

	for i := 0; i < len(input); i++ {
		elem := input[i]

		_, ok := occCount[elem]

		if ok {
			occCount[elem]++
		} else {
			occCount[elem] = 1
		}
	}

	return occCount
}

func GetHighestCount(input map[int]int) (int, int) {
	highestCountMapKey := 0
	highestCountValue := 0

	if len(input) == 0 {
		return highestCountMapKey, highestCountValue
	}

	for key, value := range input {
		if value > highestCountValue {
			highestCountMapKey = key
			highestCountValue = value
		}
	}

	return highestCountMapKey, highestCountValue
}

func GetLowestCount(input map[int]int) (int, int) {
	lowestCountMapKey := 0
	lowestCountValue := math.MaxInt

	if len(input) == 0 {
		return 0, 0
	}

	for key, value := range input {
		if value < lowestCountValue {
			lowestCountMapKey = key
			lowestCountValue = value
		}
	}

	return lowestCountMapKey, lowestCountValue
}

func DeleteMapEntry(input map[int]int, key int) map[int]int {
	delete(input, key)

	return input
}