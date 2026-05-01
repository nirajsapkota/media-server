package service

import (
	"errors"
	"net/http"
	"os"

	"nsapkota.dev/media-server/pkg/dependencies"
	"nsapkota.dev/media-server/pkg/models"
)

var (
	ErrUnknownGenre = errors.New("unknown genre")
)

type MovieGenreService struct {
	httpClient *dependencies.HTTPClientImpl[models.TMDBGenreResult]
	genreByID  map[int32]string
}

func NewMovieGenreService(
	httpClient *dependencies.HTTPClientImpl[models.TMDBGenreResult],
) *MovieGenreService {
	return &MovieGenreService{
		httpClient: httpClient,
		genreByID:  make(map[int32]string),
	}
}

func (m *MovieGenreService) Init() error {
	req, err := m.createReq()
	if err != nil {
		return err
	}
	res, err := m.httpClient.Get(req)
	if err != nil {
		return err
	}
	for _, genre := range res.Genres {
		m.genreByID[genre.ID] = genre.Name
	}
	return nil
}

func (m *MovieGenreService) GetByID(
	id int32,
) (string, error) {
	genre, ok := m.genreByID[id]
	if !ok {
		return "", ErrUnknownGenre
	}
	return genre, nil
}

func (m *MovieGenreService) createReq() (*http.Request, error) {
	req, err := http.NewRequest(
		"GET",
		"https://api.themoviedb.org/3/genre/movie/list",
		nil,
	)
	if err != nil {
		return nil, err
	}
	req.Header = m.createReqHeaders()
	return req, err
}

func (m *MovieGenreService) createReqHeaders() http.Header {
	headers := http.Header{}
	headers.Add("Authorization", "Bearer "+os.Getenv("TMDB_API_READ_TOKEN"))
	return headers
}

func (m *MovieGenreService) get() {}
