package main

import (
	"os"

	"github.com/01-edu/z01"
)

func printGrid(grid [9][9]int) {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			z01.PrintRune(rune(grid[i][j] + '0'))
			if j < 8 {
				z01.PrintRune(' ')
			}
		}
		z01.PrintRune('\n')
	}
}

func printError() {
	for _, c := range "Error\n" {
		z01.PrintRune(c)
	}
}

func isValid(grid *[9][9]int, row, col, num int) bool {
	for i := 0; i < 9; i++ {
		if grid[row][i] == num || grid[i][col] == num {
			return false
		}
	}
	startRow := row - row%3
	startCol := col - col%3
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			if grid[startRow+i][startCol+j] == num {
				return false
			}
		}
	}
	return true
}

func solve(grid *[9][9]int) bool {
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			if grid[i][j] == 0 {
				for num := 1; num <= 9; num++ {
					if isValid(grid, i, j, num) {
						grid[i][j] = num
						if solve(grid) {
							return true
						}
						grid[i][j] = 0
					}
				}
				return false
			}
		}
	}
	return true
}

func main() {
	args := os.Args[1:]
	if len(args) != 9 {
		printError()
		return
	}
	var grid [9][9]int
	for i := 0; i < 9; i++ {
		if len(args[i]) != 9 {
			printError()
			return
		}
		for j := 0; j < 9; j++ {
			if args[i][j] == '-' || args[i][j] == '.' {
				grid[i][j] = 0
			} else if args[i][j] >= '1' && args[i][j] <= '9' {
				grid[i][j] = int(args[i][j] - '0')
			} else {
				printError()
				return
			}
		}
	}
	if solve(&grid) {
		printGrid(grid)
	} else {
		printError()
	}
}
