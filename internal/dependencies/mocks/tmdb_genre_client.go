package mocks

import "nsapkota.dev/media-server/internal/models"

type TMDBGenreClient struct {
	genres models.TMDBGenreResult
}

func NewTMDBGenreClient() *TMDBGenreClient {
	return &TMDBGenreClient{}
}

func (t *TMDBGenreClient) ListGenres() (models.TMDBGenreResult, error) {
	return t.genres, nil
}

func (t *TMDBGenreClient) SetGenres(
	genres models.TMDBGenreResult,
) {
	t.genres = genres
}
