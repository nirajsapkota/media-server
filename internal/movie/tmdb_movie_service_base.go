package movie

import (
	"context"
	"errors"
	"slices"
	"strings"

	"golang.org/x/time/rate"
	"nsapkota.dev/media-server/internal/dependencies"
	"nsapkota.dev/media-server/internal/models"
)

var (
	ErrNoQueryResults     = errors.New("query returned no results")
	ErrParsingReleaseDate = errors.New("error parsing release date")
)

type TMDBMovieService struct {
	rateLimiter     *rate.Limiter
	tmdbMovieClient dependencies.TMDBMovieClient
}

func NewTMDBMovieService(
	rateLimiter *rate.Limiter,
	tmdbMovieClient dependencies.TMDBMovieClient,
) *TMDBMovieService {
	return &TMDBMovieService{
		rateLimiter:     rateLimiter,
		tmdbMovieClient: tmdbMovieClient,
	}
}

func (t *TMDBMovieService) Search(
	ctx context.Context,
	name string,
	year string,
) (models.TMDBMovie, error) {
	err := t.rateLimiter.Wait(ctx)
	if err != nil {
		return models.TMDBMovie{}, err
	}

	searchResponse, err := t.tmdbMovieClient.Search(name, year)
	if err != nil {
		return models.TMDBMovie{}, err
	}

	if len(searchResponse.Results) == 0 {
		return models.TMDBMovie{}, ErrNoQueryResults
	}

	return findBestMatchInResults(searchResponse.Results, year)
}

func findBestMatchInResults(
	results []models.TMDBMovie,
	year string,
) (models.TMDBMovie, error) {
	slices.SortFunc(results, func(a, b models.TMDBMovie) int {
		if a.Popularity > b.Popularity {
			return -1
		}
		if a.Popularity < b.Popularity {
			return 1
		}
		return 0
	})

	for _, result := range results {
		releaseYear, err := getYearFromReleaseDate(result.ReleaseDate)
		if err != nil {
			return models.TMDBMovie{}, err
		}
		if releaseYear == year {
			return result, nil
		}
	}
	return results[0], nil
}

func getYearFromReleaseDate(
	releaseDate string,
) (string, error) {
	tokens := strings.Split(releaseDate, "-")
	if len(tokens) != 3 {
		return "", ErrParsingReleaseDate
	}
	return tokens[0], nil
}
