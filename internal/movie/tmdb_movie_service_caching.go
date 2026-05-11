package movie

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"nsapkota.dev/media-server/internal/dependencies"
	"nsapkota.dev/media-server/internal/models"
)

const (
	cachePath = ".cache/tmdb/"
)

type CachingTMDBMovieService struct {
	movieCacheStore  dependencies.MovieCacheStore
	tmdbMovieService *TMDBMovieService
}

func NewCachingTMDBMovieClient(
	movieCacheStore dependencies.MovieCacheStore,
	tmdbMovieService *TMDBMovieService,
) *CachingTMDBMovieService {
	return &CachingTMDBMovieService{
		movieCacheStore:  movieCacheStore,
		tmdbMovieService: tmdbMovieService,
	}
}

func (c *CachingTMDBMovieService) Search(
	ctx context.Context,
	name string,
	year string,
) (models.TMDBMovie, error) {
	cachedMovie, err := c.readCache(name, year)
	if err == nil {
		return cachedMovie, nil
	}

	if !isCacheMiss(err) {
		return models.TMDBMovie{}, err
	}

	movie, err := c.tmdbMovieService.Search(ctx, name, year)
	if err != nil {
		return models.TMDBMovie{}, err
	}

	err = c.writeCache(name, year, movie)
	if err != nil {
		return models.TMDBMovie{}, err
	}

	return movie, nil
}

func (c *CachingTMDBMovieService) readCache(
	name string,
	year string,
) (models.TMDBMovie, error) {
	bytes, err := c.movieCacheStore.ReadFile(filepath.Join(
		cachePath,
		createCacheKey(name, year),
	))
	if err != nil {
		return models.TMDBMovie{}, err
	}
	var movie models.TMDBMovie
	if err := json.Unmarshal(bytes, &movie); err != nil {
		return models.TMDBMovie{}, fmt.Errorf("cache decode failed: %w", err)
	}
	return movie, nil
}

func isCacheMiss(
	err error,
) bool {
	return errors.Is(err, os.ErrNotExist)
}

func (c *CachingTMDBMovieService) writeCache(
	name string,
	year string,
	data models.TMDBMovie,
) error {
	bytes, err := json.Marshal(data)
	if err != nil {
		return err
	}
	return c.movieCacheStore.WriteFile(
		filepath.Join(cachePath, createCacheKey(name, year)),
		bytes,
	)
}

func createCacheKey(
	name string,
	year string,
) string {
	return fmt.Sprintf(
		"%s (%s).json",
		name,
		year,
	)
}
