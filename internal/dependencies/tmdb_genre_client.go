package dependencies

import (
	"encoding/json"
	"net/http"
	"os"

	"nsapkota.dev/media-server/internal/models"
)

type TMDBGenreClient interface {
	ListGenres() (models.TMDBGenreResult, error)
}

type TMDBGenreClientImpl struct {
}

func NewTMDBGenreClientImpl() *TMDBGenreClientImpl {
	return &TMDBGenreClientImpl{}
}

func (t *TMDBGenreClientImpl) ListGenres() (models.TMDBGenreResult, error) {
	listGenresRequest, err := makeListGenresRequest()
	if err != nil {
		return models.TMDBGenreResult{}, err
	}

	listGenresResponse, err := doListGenres(listGenresRequest)
	if err != nil {
		return models.TMDBGenreResult{}, err
	}

	return listGenresResponse, nil
}

func makeListGenresRequest() (*http.Request, error) {
	req, err := http.NewRequest(
		"GET",
		"https://api.themoviedb.org/3/genre/movie/list",
		nil,
	)
	if err != nil {
		return nil, err
	}
	req.Header = makeListGenresRequestHeaders()
	return req, err
}

func makeListGenresRequestHeaders() http.Header {
	headers := http.Header{}
	headers.Add("Authorization", "Bearer "+os.Getenv("TMDB_API_READ_TOKEN"))
	return headers
}

func doListGenres(
	listGenresRequest *http.Request,
) (models.TMDBGenreResult, error) {
	client := &http.Client{}
	response, err := client.Do(listGenresRequest)
	if err != nil {
		return models.TMDBGenreResult{}, err
	}

	return decodeListGenresResponse(response)
}

func decodeListGenresResponse(
	response *http.Response,
) (models.TMDBGenreResult, error) {
	var listGenresResponse models.TMDBGenreResult
	err := json.NewDecoder(response.Body).Decode(&listGenresResponse)
	if err != nil {
		return models.TMDBGenreResult{}, err
	}

	return listGenresResponse, nil
}
