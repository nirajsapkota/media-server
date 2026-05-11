package movie

import (
	"errors"
	"strings"

	"nsapkota.dev/media-server/internal/models"
)

var (
	ErrParsingFileName = errors.New("failed to parse file name")
)

type MovieFileParser struct {
}

func NewMovieFileParser() *MovieFileParser {
	return &MovieFileParser{}
}

func (m *MovieFileParser) Parse(
	name string,
) (models.ParsedMovieFile, error) {
	title, err := getTitle(name)
	if err != nil {
		return models.ParsedMovieFile{}, err
	}

	year, err := getYear(name)
	if err != nil {
		return models.ParsedMovieFile{}, err
	}

	return models.ParsedMovieFile{Title: title, Year: year}, nil
}

func getTitle(
	name string,
) (string, error) {
	open := strings.Index(name, "(")
	if open == -1 {
		return "", ErrParsingFileName
	}
	return strings.TrimSpace(name[:open]), nil
}

func getYear(
	name string,
) (string, error) {
	open := strings.Index(name, "(")
	close := strings.Index(name, ")")
	if open == -1 || close == -1 || open >= close {
		return "", ErrParsingFileName
	}
	return strings.TrimSpace(name[open+1 : close]), nil
}
