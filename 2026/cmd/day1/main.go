package main

import (
	"AdventOfCode/internal"
	"fmt"
	"strings"
	"sort"
	"strconv"
)

type Pair struct{
	Key string
	Value int
}

var pairs []Pair

func main() {

	// Lendo inputdo desafio
	input, err := internal.FromFile("./inputs/day1.txt")
	if err != nil {
		fmt.Println("Error loading input:", err)
		return
	}		
	
	numbers := strings.Split(input, "\n")
	fmt.Println("Total numbers in input file:", len(numbers))
	numbers_count := make(map[string]int)

	for _, number := range numbers{

		_, exists := numbers_count[number]

		if exists{
			numbers_count[number] += 1
		}else{
			numbers_count[number] = 1
		}
	}
	//fmt.Print(numbers_count)
	
	for key, value := range numbers_count{
		pairs = append(pairs, Pair{key, value})
	}

	sort.Slice(pairs, func(i, j int) bool {
    return pairs[i].Value > pairs[j].Value
	})

	var three_most_popular [3]int

	for i, value := range pairs[0:3]{
		number, err := strconv.Atoi(value.Key)

		if err != nil {
			fmt.Println("Erro na conversão:", err)
			return
		}

		three_most_popular[i] = number
	}

	fmt.Println("Three most popular:",three_most_popular)
	fmt.Println("Result:",three_most_popular[0] * three_most_popular[1] * three_most_popular[2])

	// Encontrar os 3 mais comuns

}