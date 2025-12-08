package main

import (
	"strconv"
	"strings"
)

func Part2(input []string) (int, error){
	var result int

	var armethicSym rune

	var nums []int

	for i, char := range input[len(input)-1] {
		if char != ' ' {
			interimRes := calcInterimRes(nums, armethicSym)
			result += interimRes
			armethicSym = char
			nums = nums[:0]
		}

		var numBytes []byte
		for _, row := range input[:len(input)-1] {
			numBytes = append(numBytes, row[i])
		}

		numStr := strings.TrimSpace(string(numBytes))

		if numStr != "" {
			num, err := strconv.Atoi(numStr)
		if err != nil { return 0, err }
		nums = append(nums, num)
		}
	}
	interimRes := calcInterimRes(nums, armethicSym)
	result += interimRes

	return result, nil
}

func calcInterimRes(nums []int, armethicSym rune) int {
	result := 0
	
	if armethicSym == '*' {
		result = 1
	}

	for _, num := range nums {
		if armethicSym == '+' {
			result += num
		}

		if armethicSym == '*' {
			result *= num
		}
	}

	return result
}