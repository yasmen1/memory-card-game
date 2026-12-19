package main

import (
	"fmt"
	"strings"
)

// getLevelConfig takes a level string and returns the boardSize, totalPairs, and whether the choice is valid.
func getLevelConfig(level string) (boardSize int, totalPairs int, valid bool) {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "easy", "1":
		return 4, 8, true
	case "medium", "2":
		return 6, 18, true
	case "hard", "3":
		return 8, 32, true
	default:
		return 0, 0, false
	}
}

// selectLevel prompts the player until they enter a valid difficulty level.
func selectLevel() (level string, boardSize int, totalPairs int) {
	for {
		fmt.Println("Choose difficulty level (Easy / Medium / Hard):")
		fmt.Print("> ")
		fmt.Scanln(&level)

		size, pairs, valid := getLevelConfig(level)
		if valid {
			switch strings.ToLower(strings.TrimSpace(level)) {
			case "easy", "1":
				level = "Easy"
			case "medium", "2":
				level = "Medium"
			case "hard", "3":
				level = "Hard"
			}
			return level, size, pairs
		}

		fmt.Println("Invalid choice! Please enter Easy, Medium, or Hard.\n")
	}
}
