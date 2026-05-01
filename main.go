package main

import (
	"os"

	"github.com/01-edu/z01"
)

// printGrid displays the Sudoku grid to the console.
// Each row is printed on a new line, with numbers separated by spaces.
// The grid is a 9x9 2D array (9 rows, each with 9 columns).
func printGrid(grid [9][9]int) {
	// Outer loop: go through each of the 9 rows (0 to 8)
	// i represents the current row number
	for i := 0; i < 9; i++ {
		// Inner loop: go through each column in the current row (0 to 8)
		// j represents the current column number
		for j := 0; j < 9; j++ {
			// Convert the number to a character and print it
			// grid[i][j] gives us the number at row i, column j
			// Adding '0' converts the number to its ASCII character
			// (e.g., 1 + '0' = '1', 2 + '0' = '2', etc.)
			z01.PrintRune(rune(grid[i][j] + '0'))
			// Add a space after each number except the last one in the row
			// j < 8 means we haven't reached column 8 (the 9th column)
			if j < 8 {
				z01.PrintRune(' ')
			}
		}
		// After printing all 9 numbers in a row, move to a new line
		// '\n' is the newline character that starts a new line
		z01.PrintRune('\n')
	}
}

// printError prints "Error" followed by a newline to indicate something went wrong.
// This is used when the input is invalid (wrong format) or the puzzle has no solution.
func printError() {
	// Loop through each character in the string "Error\n"
	// The "\n" at the end is a newline character (like pressing Enter)
	// range returns two values: index (ignored with _) and the character (c)
	for _, c := range "Error\n" {
		// Print each character one by one using z01.PrintRune
		z01.PrintRune(c)
	}
}

// isValid checks if it's okay to put a number in a specific cell.
// In Sudoku, a number can only be placed if:
// 1. It doesn't already exist in the same row
// 2. It doesn't already exist in the same column
// 3. It doesn't already exist in the same 3x3 box (the grid is divided into 9 boxes)
//
// Parameters:
//   - grid: the Sudoku puzzle (a 9x9 grid of numbers)
//   - row: the row position where we want to put the number (0-8)
//   - col: the column position where we want to put the number (0-8)
//   - num: the number we want to try putting there (1-9)
//
// Returns: true if the number can be placed there, false if not
func isValid(grid *[9][9]int, row, col, num int) bool {
	// === PART 1: Check the row ===
	// Loop through all 9 columns in the specified row
	// If we find the same number already in this row, it's not valid
	for i := 0; i < 9; i++ {
		// grid[row][i] means: look at row 'row', column i
		if grid[row][i] == num {
			return false // Found duplicate in row - not allowed!
		}
	}

	// === PART 2: Check the column ===
	// Loop through all 9 rows in the specified column
	// If we find the same number already in this column, it's not valid
	for i := 0; i < 9; i++ {
		// grid[i][col] means: look at row i, column 'col'
		if grid[i][col] == num {
			return false // Found duplicate in column - not allowed!
		}
	}

	// === PART 3: Check the 3x3 box ===
	// The 9x9 grid is divided into 9 smaller 3x3 boxes
	// We need to find which box our cell is in, then check that box

	// Calculate the top-left corner of the 3x3 box containing our cell
	// row%3 gives us the remainder when dividing by 3 (0, 1, or 2)
	// Subtracting this gives us the start of the box
	startRow := row - row%3 // e.g., if row=4, then startRow=4-1=3
	startCol := col - col%3 // e.g., if col=7, then startCol=7-1=6

	// Loop through the 3x3 box (3 rows and 3 columns)
	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			// Check each cell in the box
			// startRow+i and startCol+j give us the actual coordinates
			if grid[startRow+i][startCol+j] == num {
				return false // Found duplicate in box - not allowed!
			}
		}
	}

	// === PART 4: All checks passed ===
	// The number doesn't conflict with anything in its row, column, or box
	// So it's valid to place here!
	return true
}

// solve tries to find a solution for the Sudoku puzzle using recursion (a technique called backtracking).
// The idea is: find an empty cell, try putting numbers 1-9 in it, and keep going until the whole grid is filled.
//
// How backtracking works (imagine solving a maze):
// 1. Try a path (put a number in an empty cell)
// 2. If it leads to a dead end, go back and try a different path
// 3. Repeat until we find a solution or determine there's none
//
// Parameters:
//   - grid: a pointer to the 9x9 Sudoku grid (pointer so we can modify it)
//
// Returns: true if we found a solution, false if no solution exists
func solve(grid *[9][9]int) bool {
	// Go through every cell in the grid looking for an empty one (value 0)
	// i = row number (0-8), j = column number (0-8)
	for i := 0; i < 9; i++ {
		for j := 0; j < 9; j++ {
			// Check if this cell is empty (0 means empty in Sudoku)
			if grid[i][j] == 0 {
				// === Try each number from 1 to 9 ===
				// This is the "guess and check" part
				for num := 1; num <= 9; num++ {
					// First check if this number is allowed in this position
					// isValid() makes sure the number doesn't break Sudoku rules
					if isValid(grid, i, j, num) {
						// === Make a move ===
						// Temporarily place the number in the cell
						grid[i][j] = num

						// === Recursively solve the rest ===
						// Now try to fill the remaining empty cells
						// If this leads to a solution, we're done!
						if solve(grid) {
							return true // Solution found! Return true all the way up
						}

						// === Backtrack ===
						// The number we tried didn't lead to a solution
						// So we remove it and try the next number
						// Setting it back to 0 "undoes" our move
						grid[i][j] = 0
					}
				}
				// === No valid number found ===
				// We tried all numbers 1-9 and none worked in this cell
				// This means our previous choices were wrong
				// We need to go back and try different numbers (backtrack)
				return false
			}
		}
	}
	// === All cells filled ===
	// If we get here, it means we went through the entire grid
	// and didn't find any empty cells (0)
	// This means the puzzle is solved!
	return true
}

// main is the starting point of the program.
// It reads the Sudoku puzzle from command-line arguments, solves it, and prints the result.
//
// Expected input: 9 strings (one for each row), each containing 9 characters.
// - '-' or '.' means an empty cell
// - '1' through '9' means a filled cell with that number
//
// Example: ./sudoku 1-3-4--- 6-2-8--- ...
func main() {
	// === Step 1: Get command-line arguments ===
	// os.Args is a list of all arguments passed to the program
	// os.Args[0] is the program name ("./sudoku"), so we skip it with [1:]
	args := os.Args[1:]

	// === Step 2: Validate number of arguments ===
	// A Sudoku puzzle needs exactly 9 rows
	// If we don't have 9 arguments, something is wrong
	if len(args) != 9 {
		printError()
		return // Exit the program early
	}

	// === Step 3: Create the grid ===
	// Declare a 9x9 grid (array of 9 arrays, each with 9 integers)
	// This will store our Sudoku puzzle
	var grid [9][9]int

	// === Step 4: Parse each row ===
	// Loop through each of the 9 arguments (each argument = one row)
	for i := 0; i < 9; i++ {
		// Each row should be exactly 9 characters long
		if len(args[i]) != 9 {
			printError()
			return
		}

		// Loop through each character in the row string
		for j := 0; j < 9; j++ {
			// Get the current character
			char := args[i][j]

			// === Convert character to number ===
			// '-' or '.' means an empty cell (store as 0)
			if char == '-' || char == '.' {
				grid[i][j] = 0
			// '1' through '9' means a filled cell
			// Check if the character is a digit between 1 and 9
			} else if char >= '1' && char <= '9' {
				// Convert character to number
				// In ASCII, '0'=48, '1'=49, '2'=50, etc.
				// So '1'-'0' = 49-48 = 1
				grid[i][j] = int(char - '0')
			// Any other character is invalid
			} else {
				printError()
				return
			}
		}
	}

	// === Step 5: Solve the puzzle ===
	// Call the solve function to find a solution
	// We pass &grid (address of grid) because solve modifies the grid
	if solve(&grid) {
		// === Step 6: Print the solution ===
		printGrid(grid)
	} else {
		// No solution exists for this puzzle
		printError()
	}
}
