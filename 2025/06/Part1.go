package main

import (
	"strings"
	"strconv"
)

func Part1(input []string) (int, error) {
	var result int

	splitedRows, err := splitRows(input)
	if err != nil { return 0, err}

	mathChars := strings.Fields(input[len(input)-1])

	var interimRes []int
	for range mathChars {
		interimRes = append(interimRes, 0)
	}

	for _, row := range splitedRows {
		for j, num := range row {
			if mathChars[j] == "+" {
				interimRes[j] += num
			}

			if mathChars[j] == "*" {
				if interimRes[j] == 0 {
					interimRes[j] = num
				} else {
					interimRes[j] *= num
				}
			}
		}
	}

	for _, res := range interimRes {
		result += res
	}

	return result, nil
}

func splitRows(input []string) ([][]int, error) {
	var result [][]int
	for i, line := range input[:len(input)-1] {
		result = append(result, nil)

		for _, char := range strings.Fields(line) {

			charNum, err := strconv.Atoi(char)
			if err != nil { return nil, err}

			result[i] = append(result[i], charNum)
		}
	}

	return result, nil
}