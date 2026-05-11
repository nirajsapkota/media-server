package movie

import (
	"context"
	"errors"

	"nsapkota.dev/media-server/internal/models"
)

var (
	ErrRequestedMediaNotFound = errors.New("requested media could not be found")
)

type MovieCatalog struct {
	movies         []models.EnrichedMovie
	movieIDToMovie map[int32]models.EnrichedMovie
}

func NewMovieCatalog(
	ctx context.Context,
	movieDirectory string,
	movieIndexer *MovieIndexer,
	movieEnricher *MovieEnricher,
) (*MovieCatalog, error) {
	indexedMovies, err := movieIndexer.Index(movieDirectory)
	if err != nil {
		return nil, err
	}

	enrichedMovies, err := movieEnricher.EnrichIndexedMovies(ctx, indexedMovies)
	if err != nil {
		return nil, err
	}

	return &MovieCatalog{
		movies:         enrichedMovies,
		movieIDToMovie: makeMovieIDToMovieMap(enrichedMovies),
	}, nil
}

func makeMovieIDToMovieMap(
	movies []models.EnrichedMovie,
) map[int32]models.EnrichedMovie {
	movieIDToMovieMap := make(map[int32]models.EnrichedMovie)
	for _, movie := range movies {
		movieIDToMovieMap[movie.TMDBMovie.ID] = movie
	}

	return movieIDToMovieMap
}

func (m *MovieCatalog) List() []models.EnrichedMovie {
	return m.movies
}

func (m *MovieCatalog) GetByID(
	id int32,
) (models.EnrichedMovie, error) {
	movie, ok := m.movieIDToMovie[id]
	if !ok {
		return models.EnrichedMovie{}, ErrRequestedMediaNotFound
	}

	return movie, nil
}
