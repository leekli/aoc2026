package main

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestConvertInstructionsIntToList_ReturnsEmptySliceForEmptyInput(t *testing.T) {
	input := ""

	output := ConvertInstructionsIntToList(input)
	
	outputLength := len(output)

	assert.Equal(t, 0, outputLength, "Output length should be 0")
}

func TestConvertInstructionsIntToList_ReturnsSingleSliceForSingleIntInput(t *testing.T) {
	input := "57"

	output := ConvertInstructionsIntToList(input)
	outputLength := len(output)
	firstExpected := 57

	assert.Equal(t, 1, outputLength, "Output length should be 1")
	assert.Equal(t, firstExpected, output[0], "Index 1 is incorrect")
}

func TestConvertInstructionsIntToList_ReturnsSliceForMultiLineIntInput(t *testing.T) {
	input := `57
57
55`

	output := ConvertInstructionsIntToList(input)
	outputLength := len(output)
	firstExpected := 57
	secondExpected := 57
	thirdExpected := 55

	assert.Equal(t, 3, outputLength, "Output length should be 3")
	assert.Equal(t, firstExpected, output[0], "Index 1 is incorrect")
	assert.Equal(t, secondExpected, output[1], "Index 2 is incorrect")
	assert.Equal(t, thirdExpected, output[2], "Index 3 is incorrect")
}

func TestCountIntOccurances_ReturnsMapOfCounts_SingleCounts_ShouldExist(t *testing.T) {
	input := []int{57}

	output := CountIntOccurances(input)

	getTestValueCount, ok := output[57]

	assert.Equal(t, true, ok, "ok should be true")
	assert.Equal(t, 1, getTestValueCount, "test value should be 1")

	input = []int{57, 55}

	output = CountIntOccurances(input)

	getTestValueCount, ok = output[57]

	assert.Equal(t, true, ok, "ok should be true")
	assert.Equal(t, 1, getTestValueCount, "test value should be 1")

	getTestValueCount, ok = output[55]

	assert.Equal(t, true, ok, "ok should be true")
	assert.Equal(t, 1, getTestValueCount, "test value should be 1")
}

func TestCountIntOccurances_ReturnsNotExists(t *testing.T) {
	input := []int{57}

	output := CountIntOccurances(input)

	_, ok := output[58]

	assert.Equal(t, false, ok, "ok should be true")
}

func TestCountIntOccurances_ReturnsMapOfCounts_MultipleCounts_ShouldExist(t *testing.T) {
	input := []int{57, 57, 57, 57, 57}

	output := CountIntOccurances(input)

	getTestValueCount, ok := output[57]

	assert.Equal(t, true, ok, "ok should be true")
	assert.Equal(t, 5, getTestValueCount, "test value should be 5")

	input = []int{1, 1, 2, 2, 3, 3}

	output = CountIntOccurances(input)

	getTestValueCount, ok = output[1]

	assert.Equal(t, true, ok, "ok should be true")
	assert.Equal(t, 2, getTestValueCount, "test value should be 2")

	getTestValueCount, ok = output[2]

	assert.Equal(t, true, ok, "ok should be true")
	assert.Equal(t, 2, getTestValueCount, "test value should be 2")

	getTestValueCount, ok = output[3]

	assert.Equal(t, true, ok, "ok should be true")
	assert.Equal(t, 2, getTestValueCount, "test value should be 2")
}

func TestGetHighestCount_ReturnsZeroForEmptySlice(t *testing.T) {
	input := map[int]int{}

	_, value := GetHighestCount(input)

	assert.Equal(t, 0, value, "value")
}

func TestGetHighestCount_ReturnsCountForSingleElem(t *testing.T) {
	input := map[int]int{}
	input[57] = 1

	key, value := GetHighestCount(input)

	assert.Equal(t, 57, key, "key should be 57")
	assert.Equal(t, 1, value, "value should be 1")
}

func TestGetHighestCount_ReturnsHighestCountForMultipleElems(t *testing.T) {
	input := map[int]int{}
	input[57] = 2
	input[55] = 1

	key, value := GetHighestCount(input)

	assert.Equal(t, 57, key, "key should be 57")
	assert.Equal(t, 2, value, "value should be 2")
}

func TestGetLowestCount_ReturnsZeroForEmptySlice(t *testing.T) {
	input := map[int]int{}

	_, value := GetLowestCount(input)

	assert.Equal(t, 0, value, "value")
}

func TestGetLowestCount_ReturnsCountForSingleElem(t *testing.T) {
	input := map[int]int{}
	input[57] = 1

	key, value := GetLowestCount(input)

	assert.Equal(t, 57, key, "key should be 57")
	assert.Equal(t, 1, value, "value should be 1")
}

func TestGetLowestCount_ReturnsHighestCountForMultipleElems(t *testing.T) {
	input := map[int]int{}
	input[57] = 2
	input[55] = 1

	key, value := GetLowestCount(input)

	assert.Equal(t, 55, key, "key should be 55")
	assert.Equal(t, 1, value, "value should be 1")

	testInput := map[int]int{}
	testInput[43] = 5
	testInput[45] = 52
	testInput[55] = 1
	testInput[57] = 6 
	testInput[76] = 4 
	testInput[78] = 3 

	key, value = GetLowestCount(input)

	assert.Equal(t, 55, key, "key should be 55")
	assert.Equal(t, 1, value, "value should be 1")
}

func TestPart1_WithTestInput(t *testing.T) {
	input := `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

	output := Part1(input)

	assert.Equal(t, 186276, output, "output should be 186276")
}

func TestPart2_WithTestInput(t *testing.T) {
	input := `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

	output := Part2(input)

	assert.Equal(t, 193050, output, "output should be 193050")
}