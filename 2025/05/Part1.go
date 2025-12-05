package main

import (
	"strconv"
	"strings"
)

func Part1(input []string) (int, error) {
	var result int

	ids, ingredients := splitInput(input)

	for _, ingreString := range ingredients {
		ingre, err := strconv.Atoi(ingreString)
		if err != nil { return 0, err }

		for _, idRange := range ids {
			idStrings := strings.Split(idRange, "-")

			min, err := strconv.Atoi(idStrings[0])
			if err != nil { return 0, err }

			max, err := strconv.Atoi(idStrings[1])
			if err != nil { return 0, err }

			if isBetween(ingre, min, max) {
				result++
				break
			}
		}
	}

	return result, nil
}