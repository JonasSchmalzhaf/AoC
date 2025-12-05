package main

import (
	"strconv"
	"strings"
)

func Part2(input []string) (int, error){
	var result int

	ids, _ := splitInput(input)

	changed := true

	for changed {
		changed = false

		var newIds []string

		for _, idRangeI := range ids {
			overlaped := false

			for _, idRangeJ := range ids {
				if idRangeI != idRangeJ { 
					newRange, err := checkOverlap(idRangeI, idRangeJ)
					if err != nil { return 0, err }
					
					

					if newRange != idRangeI {
						overlaped = true
						changed = true
						newIds = append(newIds, newRange)
						break
					}
				}
			}

			if !overlaped {
				newIds = append(newIds, idRangeI)
			}
		}

		ids = removeDuplicateStr(newIds)
	}

	result, err := getNumberOfIds(ids)
	if err != nil { return 0, err }

	return result, nil
}

func checkOverlap(idRangeI string, idRangeJ string) (string, error) {
	idStringsI := strings.Split(idRangeI, "-")

	minI, err := strconv.Atoi(idStringsI[0])
	if err != nil { return "", err }

	maxI, err := strconv.Atoi(idStringsI[1])
	if err != nil { return "", err }

	idStringsJ := strings.Split(idRangeJ, "-")

	minJ, err := strconv.Atoi(idStringsJ[0])
	if err != nil { return "", err }

	maxJ, err := strconv.Atoi(idStringsJ[1])
	if err != nil { return "", err }

	if isBetween(minI, minJ, maxJ) && isBetween(maxI, minJ, maxJ) {
		return idRangeJ, nil
	}

	if isBetween(minI, minJ, maxJ) {
		newRange := strconv.Itoa(minJ) + "-" + strconv.Itoa(maxI) 
		return newRange, nil
	}

	if isBetween(maxI, minJ, maxJ) {
		newRange := strconv.Itoa(minI) + "-" + strconv.Itoa(maxJ)
		return newRange, nil
	}

	return idRangeI, nil
}

func getNumberOfIds(input []string) (int, error) {
	result := 0

	for _, idRange := range input {
		idStrings := strings.Split(idRange, "-")

		min, err := strconv.Atoi(idStrings[0])
		if err != nil { return 0, err }

		max, err := strconv.Atoi(idStrings[1])
		if err != nil { return 0, err }

		result += (max - min) + 1
	}

	return result, nil
}

func removeDuplicateStr(strSlice []string) []string {
    allKeys := make(map[string]bool)
    list := []string{}
    for _, item := range strSlice {
        if _, value := allKeys[item]; !value {
            allKeys[item] = true
            list = append(list, item)
        }
    }

	return list
}