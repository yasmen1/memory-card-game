
package main

import "fmt"

func displayBoard(board [][]int, matchedCards []int, firstCard, secondCard int) {
	fmt.Println("\n========== GAME BOARD ==========")

	for row := 0; row < len(board); row++ {
		for col := 0; col < len(board[row]); col++ {
			position := (row+1)*10 + (col + 1)
			value := board[row][col]

			if position == firstCard || position == secondCard || isMatched(value, matchedCards) {
				fmt.Printf(" %2d ", value)
			} else {
				fmt.Print(" # ")
			}
		}
		fmt.Println()
	}

	fmt.Println("================================")
}

func isMatched(value int, matchedCards []int) bool {
	for _, matched := range matchedCards {
		if value == matched {
			return true
		}
	}
	return false
}

func displayStats(stats Stats) {
	fmt.Println("\n---------- SCORE ----------")
	fmt.Println("Attempts:", stats.Attempts)
	fmt.Println("Pairs Found:", stats.PairsFound)
	fmt.Println("Pairs Remaining:", stats.PairsRemaining)
	fmt.Println("Score:", stats.Score)
	fmt.Println("---------------------------")
}
