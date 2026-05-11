package mocks

import (
	"fmt"

	"nsapkota.dev/media-server/internal/models"
)

type TMDBMovieClient struct {
	movies map[string]models.TMDBMovieResult
	errors map[string]error
}

func NewTMDBMovieClient() *TMDBMovieClient {
	return &TMDBMovieClient{
		movies: make(map[string]models.TMDBMovieResult),
		errors: make(map[string]error),
	}
}

func (t *TMDBMovieClient) Search(
	name string,
	year string,
) (models.TMDBMovieResult, error) {
	key := fmt.Sprintf("%s %s", name, year)
	if err, ok := t.errors[key]; ok {
		return models.TMDBMovieResult{}, err
	}
	return t.movies[key], nil
}

func (t *TMDBMovieClient) SetSearchResponse(
	name string,
	year string,
	response models.TMDBMovieResult,
) {
	t.movies[fmt.Sprintf("%s %s", name, year)] = response
}

func (t *TMDBMovieClient) SetSearchError(
	name string,
	year string,
	err error,
) {
	t.errors[fmt.Sprintf("%s %s", name, year)] = err
}
