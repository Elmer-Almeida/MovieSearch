package main

import (
	"elmer-almeida/MovieSearch/utils"
	"fmt"
)

func main() {
	utils.ShowIntro()

	fmt.Println()

	utils.ScanFile()

	utils.MoviesCount()

	// fmt.Println()

	// utils.PrintMovies()

	fmt.Println()

	var searchTerm string

	for searchTerm == "" || searchTerm == "\n" {
		searchTerm = utils.PromptUserInput()
		if searchTerm == "" || searchTerm == "\n" {
			fmt.Println()
			fmt.Println("Search term is missing...")
			fmt.Println()
		}
	}

	fmt.Println()

	movieSearchResults := utils.SearchMovies(searchTerm)

	fmt.Println()

	utils.PrintMovieSearchResults(searchTerm, movieSearchResults)

	fmt.Println()

	utils.ShowOutro()
}
