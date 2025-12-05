package main

import (
	"bufio"
	"log"
	"os"
	"fmt"
	"strings"
)

func readInput(path string) ([]string, error) {
	var input []string
	readFile, err := os.Open(path)
  	if err != nil {
        return nil, err
    }

    fileScanner := bufio.NewScanner(readFile)
 
    fileScanner.Split(bufio.ScanLines)
  
    for fileScanner.Scan() {
		input = append(input, fileScanner.Text())
    }
  
    readFile.Close()

	return input, nil
}

func main() {
	input, err := readInput("/Users/schmalzhafj/Documents/SIT-Lehrwerkstatt/AoC/2025/05/input.txt")
	if err != nil {
		log.Fatal("Read Input: ", err)
	}

	part1, err := Part1(input)
	if err != nil {
		log.Fatal("Part 1: ", err)
	}

	part2, err := Part2(input)
	if err != nil {
		log.Fatal("Part 2: ", err)
	}

	fmt.Printf("Part 1: %d\n", part1)
	fmt.Printf("Part 2: %d\n", part2)
}

func splitInput(input []string) ([]string, []string){
	var ids, ingredients []string

	for _, str := range input {
		if strings.Contains(str, "-") {
			ids = append(ids, str)
		} else if str != "" {
			ingredients = append(ingredients, str)
		}
	}

	return ids, ingredients
}

func isBetween(toCheck int, min int, max int) bool {
	if toCheck <= max && toCheck >= min {
		return true
	}

	return false
}