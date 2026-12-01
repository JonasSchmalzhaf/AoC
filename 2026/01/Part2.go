package main

import (
	"sort"
	"strconv"
)

func Part2(input []string) (int, error){
	var result int

	numCounted := make(map[int]int)

	for _, line := range input {
		num, err := strconv.Atoi(line)
		if err != nil {
			return 0, err
		}

		numCounted[num]++
	}

	keys := make([]int, 0, len(numCounted))
    for key := range numCounted {
        keys = append(keys, key)
    }
    sort.Slice(keys, func(i, j int) bool { return numCounted[keys[i]] > numCounted[keys[j]] })

    result = keys[len(keys)-1] * keys[len(keys)-2] * keys[len(keys)-3]

	return result, nil
}