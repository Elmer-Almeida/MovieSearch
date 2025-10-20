package utils

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"strings"
)

func ShowIntro() {
	fmt.Println("****************************")
	fmt.Println("** Welcome to MovieSearch **")
	fmt.Println("****************************")
}

func GetFile() *os.File {
	file, err := os.Open(MoviesListFilePath)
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

func ScanFile() {
	file, err := os.Open(MoviesListFilePath)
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

func CloseFile(file *os.File) {
	file.Close()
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

func PrintMovies() {
	for key, movie := range Movies {
		fmt.Printf("Key: %s - Value: [%s]\n", key, movie.PrintMovieItem())
	}
}

func MoviesCount() {
	var movieVerb, movieNoun string
	if len(Movies) == 1 {
		movieVerb = "is"
		movieNoun = "movie"
	} else {
		movieVerb = "are"
		movieNoun = "movies"
	}
	fmt.Printf("There %s %d %s scanned.\n", movieVerb, len(Movies), movieNoun)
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

func SearchMovies(input string) []Movie {
	fmt.Println("Searching for:", input)

	var moviesFound []Movie

	for key, movie := range Movies {
		if strings.Contains(key, input) ||
			strings.Contains(strings.ToLower(movie.name), input) ||
			strings.Contains(strings.ToLower(movie.rating), input) ||
			strings.Contains(strings.ToLower(movie.genre), input) ||
			strings.Contains(strings.ToLower(movie.releaseDate), input) {
			moviesFound = append(moviesFound, movie)
		}
	}

	return moviesFound
}

func PrintMovieSearchResults(searchTerm string, movieSearchResults []Movie) {
	var resultsVerb, resultsNoun string

	if len(movieSearchResults) == 1 {
		resultsVerb = "is"
		resultsNoun = "movie"
	} else {
		resultsVerb = "are"
		resultsNoun = "movies"
	}

	for _, movie := range movieSearchResults {
		fmt.Println(movie.PrintMovieItem())
	}

	fmt.Printf("\nThere %s %d %s found for `%s`.\n", resultsVerb, len(movieSearchResults), resultsNoun, searchTerm)
}

func ShowOutro() {
	fmt.Println("****************************")
	fmt.Println("**   End of MovieSearch   **")
	fmt.Println("****************************")
}
