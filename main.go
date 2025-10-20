package main

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strings"
)

type Movie struct {
	name        string
	rating      string
	genre       string
	releaseDate string
}

const FilePath string = "/Users/elmer/Code/go/MovieSearch/movies.txt"

var Movies map[string]Movie = make(map[string]Movie)

func main() {
	ShowIntro()

	// var file *os.File = GetFile()

	var input string

	for input == "" || input == "\n" {
		input = PromptUserInput()
		if input == "" || input == "\n" {
			fmt.Println()
			fmt.Println("Search term is missing...")
			fmt.Println()
		}
	}

	ScanFile()
	MoviesCount()

	// PrintMovies()
	// PrintMoviesKeys()

	fmt.Println()

	movieSearchResults := SearchMovies(input)
	PrintMovieSearchResults(movieSearchResults)
}

func SearchMovies(input string) []Movie {
	fmt.Println("Searching for:", input)

	var moviesFound []Movie

	for key, movie := range Movies {
		if strings.Contains(key, input) ||
			strings.Contains(movie.name, input) ||
			strings.Contains(movie.genre, input) ||
			strings.Contains(movie.rating, input) {
			moviesFound = append(moviesFound, movie)
		}
	}

	return moviesFound
}

func PrintMovieSearchResults(movieSearchResults []Movie) {
	var resultsPreposition, resultsGrammar string

	if len(movieSearchResults) == 1 {
		resultsPreposition = "is"
		resultsGrammar = "movie"
	} else {
		resultsPreposition = "are"
		resultsGrammar = "movies"
	}

	for _, movie := range movieSearchResults {
		fmt.Println(movie.PrintMovieItem())
	}

	fmt.Printf("There %s %d %s found.\n", resultsPreposition, len(movieSearchResults), resultsGrammar)
}

func ScanFile() {
	file, err := os.Open(FilePath)
	if err != nil {
		log.Fatalf("Something went wrong opening file. Error: %v\n", err)
	}

	fileItems := bufio.NewScanner(file)

	for fileItems.Scan() {
		var line string = fileItems.Text()
		var lineItems []string = strings.Split(line, "|")

		if lineItems[0] != "" && lineItems[1] != "" && lineItems[2] != "" && lineItems[3] != "" {
			name, rating, genre, releaseDate :=
				strings.ReplaceAll(strings.Trim(lineItems[0], " "), "[", ""),
				strings.Trim(lineItems[1], " "),
				strings.Trim(lineItems[2], " "),
				strings.ReplaceAll(strings.Trim(lineItems[3], " "), "]", "")
			Movies[GenerateMovieKey(name)] = Movie{name: name, rating: rating, genre: genre, releaseDate: releaseDate}
		} else {
			fmt.Println("Item not added.")
		}
	}

	file.Close()
}

func GenerateMovieKey(title string) string {
	title, err := GetMovieNameAndYear(title)
	if err != nil {
		log.Fatalf("Something went wrong extracting movie and year. Error: %v\n", err)
	}
	return strings.ToLower(title)
}

func PrintMoviesKeys() {
	for key := range Movies {
		fmt.Println(key)
	}
}

func GetFile() *os.File {
	file, err := os.Open(FilePath)
	if err != nil {
		log.Fatalf("Unable to open file. Error: %v\n", err)
	}
	return file
}

func PrintFile(file *os.File) {
	fileReader, err := io.ReadAll(file)
	if err != nil {
		log.Fatalf("Not able to read file. Error: %s\n", err)
	}
	fmt.Println(string(fileReader))
}

func CloseFile(file *os.File) {
	file.Close()
}

func ShowIntro() {
	fmt.Println("****************************")
	fmt.Println("** Welcome to MovieSearch **")
	fmt.Println("****************************")
}

func PromptUserInput() (input string) {
	fmt.Printf("Please enter search term: ")
	reader := bufio.NewReader(os.Stdin)

	input, err := reader.ReadString('\n')
	if err != nil {
		log.Fatalf("Something went wrong with getting input.\n")
	}

	return strings.ToLower(strings.Trim(input, "\n"))
}

func MoviesCount() {
	var moviePreposition, movieGrammar string
	if len(Movies) == 1 {
		moviePreposition = "is"
		movieGrammar = "movie"
	} else {
		moviePreposition = "are"
		movieGrammar = "movies"
	}
	fmt.Printf("There %s %d %s.\n", moviePreposition, len(Movies), movieGrammar)
}

func PrintMovies() {
	for key, movie := range Movies {
		fmt.Printf("Key: %s - Value: [%s]\n", key, movie.PrintMovieItem())
	}
}

func (m *Movie) PrintMovieItem() string {
	return fmt.Sprintf("[%s | %s | %s | %s]", m.name, m.rating, m.genre, m.releaseDate)
}

func GetMovieNameAndYear(movieName string) (title string, err error) {
	re, err := regexp.Compile(`^(.+?)\s*\((\d{4}(?:[-–]\d{0,4})?)\)$`)
	if err != nil {
		return "", fmt.Errorf("failed to compile regex: %v", err)
	}

	matches := re.FindStringSubmatch(movieName)
	if len(matches) != 3 {
		return "", fmt.Errorf("input format invalid: %s", movieName)
	}

	title = matches[1]
	return title, nil
}
