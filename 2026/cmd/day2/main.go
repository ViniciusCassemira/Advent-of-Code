package main

import (
    "fmt"
    "strings"
    "AdventOfCode/internal"
)

var letterSequence = map[rune]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
var letterAmount = make(map[rune]int)

func dist(from, to rune) int {
    size := len(letterSequence)
    d := (letterSequence[to] - letterSequence[from] + size) % size
    if d == 0 {
        d = size
    }
    return d
}

func main() {
    input, err := internal.FromFile("./inputs/day2.txt")
    if err != nil {
        fmt.Println("Error loading input:", err)
        return
    }
    input = strings.TrimSpace(input)

    // Parte 1
    current := 'r'
    total := 0
    for _, l := range input {
        letterAmount[l]++
        total += dist(current, l)
        current = l
    }
    fmt.Println("Parte 1:", total)

    // Parte 2
    current = 'r'
    total2 := 0
    var sb strings.Builder
    for range input {
        best := 0
        var next rune
        for l, count := range letterAmount {
            if count == 0 {
                continue
            }
            d := dist(current, l)
            if d > best {
                best = d
                next = l
            }
        }
        letterAmount[next]--
        total2 += best
        sb.WriteRune(next)
        current = next
    }
    fmt.Println("Parte 2:", total2)
    fmt.Println("Programa reorganizado:", sb.String())
}