package main

import "fmt"

func main() {
	fmt.Println(levenshteinDistance("cat", "cut"))
	fmt.Println(levenshteinDistance("python", "marathon"))

}

func levenshteinDistance(a, b string) int {
	word1 := []rune(a)
	word2 := []rune(b)

	grid := make([][]int, len(word1)+1)

	for i := range grid {
		grid[i] = make([]int, len(word2)+1)
	}

	// Initialise the grid's empty prefixes
	for i := 0; i <= len(word1); i++ {
		grid[i][0] = i
	}

	for j := 0; j <= len(word2); j++ {
		grid[0][j] = j
	}

	// Compare prefixes.
	for i := 1; i <= len(word1); i++ {
		for j := 1; j <= len(word2); j++ {
			if word1[i-1] == word2[j-1] {
				grid[i][j] = grid[i-1][j-1]
			} else {
				replace := grid[i-1][j-1]
				delete := grid[i-1][j]
				insert := grid[i][j-1]

				smallest := replace

				if delete < smallest {
					smallest = delete
				}

				if insert < smallest {
					smallest = insert
				}

				grid[i][j] = smallest + 1
			}
		}
	}

	return grid[len(word1)][len(word2)]

}
