package main

import (
	"fmt"
	"math/rand"
	"time"
)

func createBoard(size int, totalPairs int) [][]int {
	values := []int{}

	for i := 1; i <= totalPairs; i++ {
		values = append(values, i, i)
	}

	shuffled := rand.Perm(len(values))
	board := make([][]int, size)

	for row := 0; row < size; row++ {
		board[row] = make([]int, size)

		for col := 0; col < size; col++ {
			board[row][col] = values[shuffled[row*size+col]]
		}
	}

	return board
}

func clearScreen() {
	fmt.Print("\033c")
}

func main() {
	fmt.Println("Welcome to Memory Card Game!")

	var name string
	fmt.Print("Enter your name: ")
	fmt.Scanln(&name)

	level, size, totalPairs := selectLevel()

	fmt.Println("Welcome", name, "!")

	board := createBoard(size, totalPairs)
	stats := NewStats(totalPairs)
	matchedCards := []int{}

	levelNumber := 1
	if level == "Medium" {
		levelNumber = 2
	} else if level == "Hard" {
		levelNumber = 3
	}

	for stats.PairsRemaining > 0 {
		clearScreen()

		displayBoard(board, matchedCards, 0, 0)
		displayStats(stats)

		var firstCard, secondCard int

		fmt.Print("Choose first card (example 12): ")
		_, err := fmt.Scan(&firstCard)
		if err != nil {
			fmt.Println("It should be only numbers.")
			time.Sleep(1500 * time.Millisecond)
			continue
		}

		if !ValidateCardNumber(firstCard, size) {
			time.Sleep(1500 * time.Millisecond)
			continue
		}

		row, col := parseCardPosition(firstCard)
		value := board[row-1][col-1]

		if isMatched(value, matchedCards) {
			fmt.Println("This card is already matched!")
			time.Sleep(1500 * time.Millisecond)
			continue
		}
		
		displayBoard(board, matchedCards, firstCard, 0)

		fmt.Print("Choose second card (example 23): ")
		fmt.Scan(&secondCard)

		if !ValidateMove(firstCard, secondCard, levelNumber, matchedCards, board) {
			continue
		}

		displayBoard(board, matchedCards, firstCard, secondCard)

		matched := CheckMatch(firstCard, secondCard, board)
		UpdateStats(&stats, matched)

		if matched {
			matchedCards = append(matchedCards, value)
		} else {
			fmt.Println("Not a match. Try again.")
			time.Sleep(2 * time.Second)
		}
	}

	clearScreen()
	displayBoard(board, matchedCards, 0, 0)
	displayStats(stats)

	fmt.Println("Congratulations! You won!")
	fmt.Println("Thanks for playing!")
}
