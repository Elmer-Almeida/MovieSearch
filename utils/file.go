package utils

import (
	"bufio"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
)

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
