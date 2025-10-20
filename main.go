package main

import (
	"elmer-almeida/MovieSearch/utils"
	"fmt"
)

func main() {
	utils.ShowIntro()

	var input string

	for input == "" || input == "\n" {
		input = utils.PromptUserInput()
		if input == "" || input == "\n" {
			fmt.Println()
			fmt.Println("Search term is missing...")
			fmt.Println()
		}
	}

	utils.ScanFile()
	utils.MoviesCount()

	fmt.Println()

	movieSearchResults := utils.SearchMovies(input)
	utils.PrintMovieSearchResults(movieSearchResults)
}
