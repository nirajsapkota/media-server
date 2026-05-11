package movie

import (
	"errors"

	"nsapkota.dev/media-server/internal/dependencies"
	"nsapkota.dev/media-server/internal/models"
)

var (
	ErrUnknownGenre = errors.New("unknown genre")
)

type TMDBGenreService struct {
	genreIDToName map[int32]string
}

func NewTMDBGenreService(
	tmdbGenreClient dependencies.TMDBGenreClient,
) (*TMDBGenreService, error) {
	genres, err := tmdbGenreClient.ListGenres()
	if err != nil {
		return nil, err
	}

	return &TMDBGenreService{
		genreIDToName: makeGenreIDToNameMap(genres),
	}, nil
}

func (m *TMDBGenreService) GetGenreNameFromID(
	id int32,
) (string, error) {
	genreName, ok := m.genreIDToName[id]
	if !ok {
		return "", ErrUnknownGenre
	}
	return genreName, nil
}

func makeGenreIDToNameMap(
	listGenresResponse models.TMDBGenreResult,
) map[int32]string {
	genreIDToName := make(map[int32]string)
	for _, genre := range listGenresResponse.Genres {
		genreIDToName[genre.ID] = genre.Name
	}
	return genreIDToName
}
