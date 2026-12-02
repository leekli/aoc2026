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