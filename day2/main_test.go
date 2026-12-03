package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConvertInstructionsToList_ReturnsEmptySliceForEmptyInput(t *testing.T) {
	input := ""

	output := ConvertInstructionsToList(input)
	
	outputLength := len(output)

	assert.Equal(t, 0, outputLength, "Output length should be 0")
}

func TestConvertInstructionsToList_ReturnsSingleSliceForSingleInput(t *testing.T) {
	input := "abc"

	output := ConvertInstructionsToList(input)
	outputLength := len(output)
	firstExpected := "a"
	secondExpected := "b"
	thirdExpected := "c"

	assert.Equal(t, 3, outputLength, "Output length should be 3")
	assert.Equal(t, firstExpected, output[0], "Index 0 is incorrect")
	assert.Equal(t, secondExpected, output[1], "Index 1 is incorrect")
	assert.Equal(t, thirdExpected, output[2], "Index 2 is incorrect")
}

func TestGetRepeatedWaypointsString_ReturnsZeroForEmptyInput(t *testing.T) {
	rawInput := ""
	input := ConvertInstructionsToList(rawInput)

	output := GetRepeatedWaypointsString(input)
	
	outputLength := len(output)

	assert.Equal(t, 0, outputLength, "Output length should be 0")
	assert.Equal(t, "", output, "Output should be an empty string")
}

func TestGetRepeatedWaypointsString_ReturnsOneRepeatedString_ForSingleInput(t *testing.T) {
	rawInput := "o"
	input := ConvertInstructionsToList(rawInput)

	output := GetRepeatedWaypointsString(input)
	
	outputLength := len(output)

	assert.Equal(t, 12, outputLength, "Output length should be 12")
	assert.Equal(t, "roygbvroygbv", output, "Output did not match expected")
}

func TestGetRepeatedWaypointsString_ReturnsOneRepeatedString_ForMultipleInput(t *testing.T) {
	rawInput := "obbvb"
	input := ConvertInstructionsToList(rawInput)

	output := GetRepeatedWaypointsString(input)
	
	outputLength := len(output)

	assert.Equal(t, 36, outputLength, "Output length should be 36")
	assert.Equal(t, "roygbvroygbvroygbvroygbvroygbvroygbv", output, "Output did not match expected")
}

func TestTravelSingleDistance_ReturnsDistanceTravelledAndEndPosition_Move1PositionFromStart(t *testing.T) {
	waypointStr := "roygbvroygbv"
	travelTo := "o"
	startPos := 0

	distance, endPos := TravelSingleDistance(waypointStr, travelTo, startPos)

	assert.Equal(t, 1, distance, "distance should be 1")
	assert.Equal(t, 1, endPos, "endPos should be 1")
}

func TestTravelSingleDistance_ReturnsDistanceTravelledAndEndPosition_MoveFromLaterStartPos(t *testing.T) {
	waypointStr := "roygbvroygbv"
	travelTo := "b"
	startPos := 1

	distance, endPos := TravelSingleDistance(waypointStr, travelTo, startPos)

	assert.Equal(t, 3, distance, "distance should be 3")
	assert.Equal(t, 4, endPos, "endPos should be 4")
}

func TestTravelSingleDistance_ReturnsDistanceTravelledAndEndPosition_MoveFull6Places(t *testing.T) {
	waypointStr := "roygbvroygbv"
	travelTo := "b"
	startPos := 4

	distance, endPos := TravelSingleDistance(waypointStr, travelTo, startPos)

	assert.Equal(t, 6, distance, "distance should be 6")
	assert.Equal(t, 10, endPos, "endPos should be 10")
}

func TestPart1_ReturnsDistanceTravelled_WithTestData(t *testing.T) {
	instructions := "obbvb"

	output := Part1(instructions)

	assert.Equal(t, 16, output, "output should be 16")

	instructions = "roygbv"

	output = Part1(instructions)

	assert.Equal(t, 11, output, "output should be 11")

	instructions = "vbgyor"

	output = Part1(instructions)

	assert.Equal(t, 30, output, "output should be 30")

	instructions = "vvvvvv"

	output = Part1(instructions)

	assert.Equal(t, 35, output, "output should be 35")
}

func TestFindJumpCount_ReturnsJumpCount(t *testing.T) {
	source := "r"
	dest := "v"

	output := FindJumpCount(source, dest)

	assert.Equal(t, 5, output, "output should be 5")

	source = "v"
	dest = "b"

	output = FindJumpCount(source, dest)

	assert.Equal(t, 5, output, "output should be 5")

	source = "b"
	dest = "y"

	output = FindJumpCount(source, dest)

	assert.Equal(t, 4, output, "output should be 4")

	source = "o"
	dest = "g"

	output = FindJumpCount(source, dest)

	assert.Equal(t, 2, output, "output should be 2")

	source = "v"
	dest = "r"

	output = FindJumpCount(source, dest)

	assert.Equal(t, 1, output, "output should be 1")

	source = "r"
	dest = "r"

	output = FindJumpCount(source, dest)

	assert.Equal(t, 6, output, "output should be 6")
}

func TestBuildInstructionsMap_ReturnsMapOfCounts(t *testing.T) {
	input := "a"

	output := BuildInstructionsMap(input)

	getTestValueCount, ok := output["a"]

	assert.Equal(t, true, ok, "ok should be true")
	assert.Equal(t, 1, getTestValueCount, "test value should be 1")

	input = "abc"

	output = BuildInstructionsMap(input)

	getTestValueCount, ok = output["a"]

	assert.Equal(t, true, ok, "ok should be true")
	assert.Equal(t, 1, getTestValueCount, "test value should be 1")

	getTestValueCount, ok = output["b"]

	assert.Equal(t, true, ok, "ok should be true")
	assert.Equal(t, 1, getTestValueCount, "test value should be 1")

	input = "abbccc"

	output = BuildInstructionsMap(input)

	getTestValueCount, ok = output["a"]

	assert.Equal(t, true, ok, "ok should be true")
	assert.Equal(t, 1, getTestValueCount, "test value should be 1")

	getTestValueCount, ok = output["b"]

	assert.Equal(t, true, ok, "ok should be true")
	assert.Equal(t, 2, getTestValueCount, "test value should be 2")

	getTestValueCount, ok = output["c"]

	assert.Equal(t, true, ok, "ok should be true")
	assert.Equal(t, 3, getTestValueCount, "test value should be 3")
}

func TestRearrangeInstructions_ReturnsRearrangedString_SingleInput(t *testing.T) {
	instructions := "r"

	rearrangedOutput := RearrangeInstructions(instructions)

	assert.Equal(t, 1, len(rearrangedOutput), "length should be 1")
	assert.Equal(t, "r", rearrangedOutput, "distance should be 'r'")
}

func TestRearrangeInstructions_ReturnsRearrangedString_NoNeedRearrange(t *testing.T) {
	instructions := "ro"

	rearrangedOutput := RearrangeInstructions(instructions)

	assert.Equal(t, 2, len(rearrangedOutput), "length should be 2")
	assert.Equal(t, "ro", rearrangedOutput, "distance should be 'ro'")

	instructions = "rybryb"

	rearrangedOutput = RearrangeInstructions(instructions)

	assert.Equal(t, 6, len(rearrangedOutput), "length should be 6")
	assert.Equal(t, "rrbbyy", rearrangedOutput, "distance should be 'rrbbyy'")

	instructions = "vrvbvg"

	rearrangedOutput = RearrangeInstructions(instructions)

	assert.Equal(t, 6, len(rearrangedOutput), "length should be 6")
	assert.Equal(t, "rvvvbg", rearrangedOutput, "distance should be 'rvvvbg'")
}

func TestPart2_ReturnsDistanceTravelled_WithTestData(t *testing.T) {
	instructions := "rybryb"

	output := Part2(instructions)

	assert.Equal(t, 32, output, "output should be 32")

	instructions = "vrvbvg"

	output = Part2(instructions)

	assert.Equal(t, 33, output, "output should be 33")

	instructions = "groovyyoyo"

	output = Part2(instructions)

	assert.Equal(t, 55, output, "output should be 55")

	instructions = "roygbvroygbvroygbv"

	output = Part2(instructions)

	assert.Equal(t, 103, output, "output should be 103")
}