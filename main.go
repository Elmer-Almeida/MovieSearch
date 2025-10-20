package main

import (
	"elmer-almeida/MovieSearch/utils"
	"fmt"
)

func main() {
	utils.ShowIntro()

	utils.ScanFile()
	utils.MoviesCount()

	var input string

	for input == "" || input == "\n" {
		input = utils.PromptUserInput()
		if input == "" || input == "\n" {
			fmt.Println()
			fmt.Println("Search term is missing...")
			fmt.Println()
		}
	}

	fmt.Println()

	movieSearchResults := utils.SearchMovies(input)
	utils.PrintMovieSearchResults(movieSearchResults)
}
