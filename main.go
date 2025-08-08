package main

import (
	"fmt"
	"strconv"
	"strings"
)

func main() {
	result := []string{"3:0", "2:3"}
	winner := Points(result)
	fmt.Println(winner)
}

func Points(games []string) int {
	total := 0
	for _, game := range games {
		parts := strings.Split(game, ":")
		x, _ := strconv.Atoi(parts[0])
		y, _ := strconv.Atoi(parts[1])
		if x > y {
			total += 3
		} else if x < y {
			total += 0
		} else {
			total += 1
		}
	}
	return total
}
