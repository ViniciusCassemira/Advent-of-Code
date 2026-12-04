package main

import (
	"fmt"
	"AdventOfCode/internal"
)

var initial_letter rune = 'r'
var current_letter_sequence_value int = 0

var total_steps int = 0

func main(){

	// Lendo input do desafio
	input, err := internal.FromFile("./inputs/day2.txt")
	if err != nil {
		fmt.Println("Error loading input:", err)
		return
	}	
	letterSequence := make(map[rune]int)
	letterSequence['r'] = 0
	letterSequence['o'] = 1
	letterSequence['y'] = 2
	letterSequence['g'] = 3
	letterSequence['b'] = 4
	letterSequence['v'] = 5

	// Iterando sobre cada caractere do inputd
	for _, letter := range input{
		letter_sequence_value_target := letterSequence[letter]
		size := len(letterSequence)

		distance := (letter_sequence_value_target - current_letter_sequence_value + size) % size

		if distance == 0 {
			distance = size
		}

		total_steps += distance
		current_letter_sequence_value = letter_sequence_value_target
	}

	fmt.Println("Total steps:",total_steps)
}