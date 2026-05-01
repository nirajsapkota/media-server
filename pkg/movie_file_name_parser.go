package service

import (
	"errors"
	"strings"
)

var (
	ErrParsingFileName = errors.New("failed to parse file name")
)

type ParsedMovieFileName struct {
	Title string
	Year  string
}

type MovieFileNameParser struct {
}

func NewMovieFileParser() *MovieFileNameParser {
	return &MovieFileNameParser{}
}

func (m *MovieFileNameParser) Parse(
	name string,
) (ParsedMovieFileName, error) {
	title, err := getTitle(name)
	if err != nil {
		return ParsedMovieFileName{}, err
	}

	year, err := getYear(name)
	if err != nil {
		return ParsedMovieFileName{}, err
	}

	return ParsedMovieFileName{Title: title, Year: year}, nil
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
