package main

import (
	"fmt"
	"os"
	"strings"
)

// string of 6 chars - r, o, y, g, b, v (starts at r)
// given some input such as 'obbvb' it moves to next char available in the main 'roygbv' sequence (could be 1 to 6 steps forward)
// count how many steps forward it takes (e.g. 'obbvb' is 1, 3, 6, 1, 5 steps = 16)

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
	// convert instructions to list
	instructionsList := ConvertInstructionsToList(input)

	// generate repeated waypoints string
	wayPointsStr := GetRepeatedWaypointsString(instructionsList)

	// set up distance travelled var
	totalDistance := 0

	// Set up initital starting position of waypoints string at the start
	startPos := 0

	// loop through instructions list, do TravelSingleDistance for each tracking: startpos, endpos, distance travelled individually
	for i := 0; i < len(instructionsList); i++ {
		travelTo := string(instructionsList[i])

		singleDistance, endPos := TravelSingleDistance(wayPointsStr, travelTo, startPos)

		totalDistance += singleDistance
		startPos = endPos
	}

	// return distance travelled var
	return totalDistance
}

func Part2(input string) int {
	// ONLY NEW STEP: REARRANGE THE INPUT INTO BEST POSSIBLE JUMPS
	rearrangedInput := RearrangeInstructions(input)

	// convert instructions to list
	instructionsList := ConvertInstructionsToList(rearrangedInput)

	// generate repeated waypoints string
	wayPointsStr := GetRepeatedWaypointsString(instructionsList)

	// set up distance travelled var
	totalDistance := 0

	// Set up initital starting position of waypoints string at the start
	startPos := 0

	// loop through instructions list, do TravelSingleDistance for each tracking: startpos, endpos, distance travelled individually
	for i := 0; i < len(instructionsList); i++ {
		travelTo := string(instructionsList[i])

		singleDistance, endPos := TravelSingleDistance(wayPointsStr, travelTo, startPos)

		totalDistance += singleDistance
		startPos = endPos
	}

	// return distance travelled var
	return totalDistance
}

func readFileToString(filePath string) (string, error) {
	content, err := os.ReadFile(filePath)

	if err != nil {
		return "", err
	}
	
	return string(content), nil
}

func ConvertInstructionsToList(input string) []string {
	return strings.Split(input, "");
}

func GetRepeatedWaypointsString(instructions []string) string {
	if len(instructions) == 0 {
		return ""
	}

	// Repeat waypoint 6 char string depending on how many instructions there are, add 1 more for good luck ;-)
	waypoints := strings.Repeat("roygbv", len(instructions) + 1)

	return waypoints
}

func TravelSingleDistance(waypointString string, travelTo string, startPos int) (int, int) {
	// waypointString: the whole waypoint repeated string
	// travelTo: the next single char from the instructions (input)
	// startPos: the index we're starting from (currently on)

	// returns:
	// --> int 1: distance travelled
	// --> int 2: end position (passes to next call if needed)
	distanceTravelled := 0
	endPos := 0

	for i := startPos; i < len(waypointString); i++ {
		currentChar := string(waypointString[i])

		if currentChar == travelTo && startPos == i {
			distanceTravelled = 6
			endPos = startPos + 6

			return distanceTravelled, endPos
		}

		if currentChar == travelTo {
			endPos = startPos + distanceTravelled

			return distanceTravelled, endPos
		}
		
		distanceTravelled++
	}

	return distanceTravelled, endPos
}

func FindJumpCount(source string, dest string) int {
	waypointString := "roygbv"

	jumpCount := 0

	sourcePos := strings.Index(waypointString, source)
	destPos := strings.Index(waypointString, dest)

	jumpCount = destPos - sourcePos

	if jumpCount < 0 {
		jumpCount = 6 + jumpCount
	}

	if jumpCount == 0 {
		jumpCount = 6
	}

	return jumpCount
}

func BuildInstructionsMap(input string) map[string]int {
	occCount := make(map[string]int)

	for i := 0; i < len(input); i++ {
		elem := string(input[i])

		_, ok := occCount[elem]

		if ok {
			occCount[elem]++
		} else {
			occCount[elem] = 1
		}
	}

	return occCount
}

func RearrangeInstructions(input string) string {
	waypointString := "roygbv"
	rearrangedStr := ""

	if len(input) == 1 {
		return input
	}

	// build instructions map
	instructionsMap := BuildInstructionsMap(input)

	// put 'r' at start of string, decrement and remove from map (delete if now 0). always starts @ r
	rearrangedStr += "r"

	instructionsMap["r"]--

	rValue, _ := instructionsMap["r"]

	if rValue <= 0 {
		delete(instructionsMap, "r")
	}

	// loop through map and work through each instruction to find the highest distance between the 2 chars, track distance
	// largest number wins, add to stringbuilder, remove from map (delete if empty), start again
	highestJumpCount := 0

	for len(instructionsMap) > 0 {
		for key, _ := range instructionsMap {
			strLastChar := rearrangedStr[len(rearrangedStr)-1:]

			jumpCount := FindJumpCount(strLastChar, key)

			if jumpCount > highestJumpCount {
				highestJumpCount = jumpCount
			}
		}

		latestChar := rearrangedStr[len(rearrangedStr)-1:]
		sourcePos := strings.Index(waypointString, latestChar)
		jumpToPos := (sourcePos + highestJumpCount) % len(waypointString)
		charToAdd := string(waypointString[jumpToPos])

		rearrangedStr += charToAdd

		instructionsMap[charToAdd]--

		value, _ := instructionsMap[charToAdd]

		if value <= 0 {
			delete(instructionsMap, charToAdd)
		}

		highestJumpCount = 0
	}

	return rearrangedStr
}