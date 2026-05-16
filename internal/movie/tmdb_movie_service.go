package movie

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/time/rate"
	"nsapkota.dev/media-server/internal/dependencies"
	"nsapkota.dev/media-server/internal/models"
)

const (
	cachePath = ".cache/tmdb/"
)

var (
	ErrNoQueryResults     = errors.New("query returned no results")
	ErrParsingReleaseDate = errors.New("error parsing release date")
)

type TMDBMovieService struct {
	rateLimiter     *rate.Limiter
	filesystemCache dependencies.FilesystemCache
	tmdbMovieClient dependencies.TMDBMovieClient
}

func NewTMDBMovieService(
	rateLimiter *rate.Limiter,
	filesystemCache dependencies.FilesystemCache,
	tmdbMovieClient dependencies.TMDBMovieClient,
) *TMDBMovieService {
	return &TMDBMovieService{
		rateLimiter:     rateLimiter,
		filesystemCache: filesystemCache,
		tmdbMovieClient: tmdbMovieClient,
	}
}

func (t *TMDBMovieService) Search(
	ctx context.Context,
	name string,
	year string,
) (models.TMDBMovie, error) {
	movie, err := t.searchCacheForMovie(name, year)
	if err == nil {
		return movie, nil
	}

	if isNotCacheMiss(err) {
		return models.TMDBMovie{}, err
	}

	movie, err = t.searchTMDB(ctx, name, year)
	if err != nil {
		return models.TMDBMovie{}, err
	}

	err = t.writeMovieToCache(name, year, movie)
	if err != nil {
		return models.TMDBMovie{}, err
	}

	return movie, nil
}

func (t *TMDBMovieService) searchCacheForMovie(
	name string,
	year string,
) (models.TMDBMovie, error) {
	bytes, err := t.filesystemCache.Read(createCacheKey(name, year))
	if err != nil {
		return models.TMDBMovie{}, err
	}

	var movie models.TMDBMovie
	if err := json.Unmarshal(bytes, &movie); err != nil {
		return models.TMDBMovie{}, fmt.Errorf("cache decode failed: %w", err)
	}

	return movie, nil
}

func createCacheKey(
	name string,
	year string,
) string {
	return filepath.Join(
		cachePath,
		fmt.Sprintf("%s (%s).json", name, year),
	)
}

func isNotCacheMiss(
	err error,
) bool {
	return !errors.Is(err, os.ErrNotExist)
}

func (t *TMDBMovieService) searchTMDB(
	ctx context.Context,
	name string,
	year string,
) (models.TMDBMovie, error) {
	err := t.rateLimiter.Wait(ctx)
	if err != nil {
		return models.TMDBMovie{}, err
	}

	response, err := t.tmdbMovieClient.Search(name, year)
	if err != nil {
		return models.TMDBMovie{}, err
	}

	if len(response.Results) == 0 {
		return models.TMDBMovie{}, ErrNoQueryResults
	}

	return findBestMatchingMovie(response.Results, year)
}

func findBestMatchingMovie(
	results []models.TMDBMovie,
	year string,
) (models.TMDBMovie, error) {
	slices.SortFunc(results, inOrderOfHighestPopularity)
	for _, result := range results {
		isReleaseYearMatch, err := isReleaseYearMatch(result.ReleaseDate, year)
		if err != nil {
			return models.TMDBMovie{}, err
		}
		if isReleaseYearMatch {
			return result, nil
		}
	}
	return results[0], nil
}

func inOrderOfHighestPopularity(
	a models.TMDBMovie,
	b models.TMDBMovie,
) int {
	if a.Popularity > b.Popularity {
		return -1
	}
	if a.Popularity < b.Popularity {
		return 1
	}
	return 0
}

func isReleaseYearMatch(
	releaseDate string,
	year string,
) (bool, error) {
	releaseYear, err := parseReleaseYearFromReleaseDate(releaseDate)
	if err != nil {
		return false, err
	}
	return year == releaseYear, nil
}

func parseReleaseYearFromReleaseDate(
	releaseDate string,
) (string, error) {
	tokens := strings.Split(releaseDate, "-")
	if len(tokens) != 3 {
		return "", ErrParsingReleaseDate
	}
	return tokens[0], nil
}

func (t *TMDBMovieService) writeMovieToCache(
	name string,
	year string,
	data models.TMDBMovie,
) error {
	bytes, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return t.filesystemCache.Write(
		createCacheKey(name, year),
		bytes,
	)
}
