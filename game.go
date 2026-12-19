package main

import (
	"fmt"
	"strconv"
)

func ValidateCardNumber(card int, maxSize int) bool {
	if card <= 0 {
		fmt.Println("It should be only numbers.")
		return false
	}

	strCard := strconv.Itoa(card)
	for i := 0; i < len(strCard); i++ {
		if strCard[i] < '0' || strCard[i] > '9' {
			fmt.Println("It should be only numbers.")
			return false
		}
	}

	row, col := parseCardPosition(card)
	if row < 1 || row > maxSize || col < 1 || col > maxSize {
		fmt.Println("Invalid card position!")
		return false
	}

	return true
}

func parseCardPosition(card int) (int, int) {
	return card / 10, card % 10
}

func getMaxSize(difficultyLevel int) int {
	switch difficultyLevel {
	case 1:
		return 4
	case 2:
		return 6
	case 3:
		return 8
	default:
		return 0
	}
}

func ValidateMove(firstCarde, secondCard, difficultyLevel int, matchedCards []int, cardList [][]int) bool {
	row1, col1 := parseCardPosition(firstCarde)
	row2, col2 := parseCardPosition(secondCard)
	maxSize := getMaxSize(difficultyLevel)

	if row1 <= 0 || col1 <= 0 || row2 <= 0 || col2 <= 0 {
		fmt.Println("You cannot choose a number less than 1 for both row and column.")
		return false
	}
	if row1 > maxSize || col1 > maxSize {
		fmt.Printf("The first card is not on the board. Choose numbers between 1 and %d for both row and column.\n", maxSize)
		return false
	}
	if row2 > maxSize || col2 > maxSize {
		fmt.Printf("The second card is not on the board. Choose numbers between 1 and %d for both row and column.\n", maxSize)
		return false
	}

	if firstCarde == secondCard {
		fmt.Println("You cannot choose the same card twice.")
		return false
	}
	firstMatched := false
	secondMatched := false
	firstVal := cardList[row1-1][col1-1]
	secondVal := cardList[row2-1][col2-1]
	for i := 0; i < len(matchedCards); i++ {
		if firstVal == matchedCards[i] {
			firstMatched = true
		}
		if secondVal == matchedCards[i] {
			secondMatched = true
		}
	}
	if firstMatched && secondMatched {
		fmt.Println("Both cards you chose are already matched.")
		return false
	}
	if firstMatched {
		fmt.Println("The first card you chose is already matched.")
		return false
	}
	if secondMatched {
		fmt.Println("The second card you chose is already matched.")
		return false
	}
	return true
}

func CheckMatch(firstCarde, secondCard int, cardList [][]int) bool {
	row1, col1 := parseCardPosition(firstCarde)
	row2, col2 := parseCardPosition(secondCard)
	if cardList[row1-1][col1-1] == cardList[row2-1][col2-1] {
		fmt.Println("Match found! Great job.")
		return true
	}

	return false
}
