package movie

import (
	"context"
	"errors"

	"nsapkota.dev/media-server/internal/models"
)

type MovieEnricher struct {
	tmdbMovieService *CachingTMDBMovieService
	tmdbGenreService *TMDBGenreService
}

func NewMovieEnricher(
	tmdbMovieService *CachingTMDBMovieService,
	tmdbGenreService *TMDBGenreService,
) *MovieEnricher {
	return &MovieEnricher{
		tmdbMovieService: tmdbMovieService,
		tmdbGenreService: tmdbGenreService,
	}
}

func (m *MovieEnricher) EnrichIndexedMovies(
	ctx context.Context,
	indexedMovies []models.IndexedMovie,
) ([]models.EnrichedMovie, error) {
	var result []models.EnrichedMovie
	for _, movie := range indexedMovies {
		enrichedMovie, err := m.enrichMovie(ctx, movie)
		if err != nil {
			if errors.Is(err, ErrNoQueryResults) {
				continue
			}
			return nil, err
		}
		result = append(result, enrichedMovie)
	}
	return result, nil
}

func (m *MovieEnricher) enrichMovie(
	ctx context.Context,
	indexedMovie models.IndexedMovie,
) (models.EnrichedMovie, error) {
	tmdbMovie, err := m.tmdbMovieService.Search(
		ctx,
		indexedMovie.Title,
		indexedMovie.Year,
	)
	if err != nil {
		return models.EnrichedMovie{}, err
	}

	genres, err := m.genreIDsToGenres(tmdbMovie.GenreIDs)
	if err != nil {
		return models.EnrichedMovie{}, err
	}

	return models.EnrichedMovie{
		IndexedMovie: indexedMovie,
		TMDBMovie:    tmdbMovie,
		Genres:       genres,
	}, nil
}

func (m *MovieEnricher) genreIDsToGenres(
	genreIDs []int32,
) ([]string, error) {
	var genres []string
	for _, genreID := range genreIDs {
		genre, err := m.tmdbGenreService.GetGenreNameFromID(genreID)
		if err != nil {
			return nil, err
		}
		genres = append(genres, genre)
	}
	return genres, nil
}
