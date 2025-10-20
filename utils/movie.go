package utils

import (
	"fmt"
)

type Movie struct {
	name        string
	rating      string
	genre       string
	releaseDate string
}

func (m *Movie) PrintMovieItem() string {
	return fmt.Sprintf("[%s | %s | %s | %s]", m.name, m.rating, m.genre, m.releaseDate)
}
