package dependencies

import (
	"encoding/json"
	"net/http"
	"net/url"
	"os"

	"nsapkota.dev/media-server/internal/models"
)

type TMDBMovieClient interface {
	Search(
		name string,
		year string,
	) (models.TMDBMovieResult, error)
}

type TMDBMovieClientImpl struct {
}

func NewTMDBMovieClientImpl() *TMDBMovieClientImpl {
	return &TMDBMovieClientImpl{}
}

func (t *TMDBMovieClientImpl) Search(
	name string,
	year string,
) (models.TMDBMovieResult, error) {
	movieSearchRequest, err := makeMovieSearchRequest(name, year)
	if err != nil {
		return models.TMDBMovieResult{}, err
	}

	movieSearchResponse, err := doMovieSearch(movieSearchRequest)
	if err != nil {
		return models.TMDBMovieResult{}, err
	}

	return movieSearchResponse, nil
}

func makeMovieSearchRequest(
	name string,
	year string,
) (*http.Request, error) {
	req, err := http.NewRequest(
		"GET",
		"https://api.themoviedb.org/3/search/movie",
		nil,
	)
	if err != nil {
		return nil, err
	}
	req.URL.RawQuery = makeMovieSearchRequestParams(name, year)
	req.Header = makeMovieSearchRequestHeaders()
	return req, err
}

func makeMovieSearchRequestParams(
	name string,
	year string,
) string {
	if year == "Unknown" {
		year = "first_air_date_year"
	}
	params := url.Values{}
	params.Add("query", name)
	params.Add("include_adult", "false")
	params.Add("year", year)
	return params.Encode()
}

func makeMovieSearchRequestHeaders() http.Header {
	headers := http.Header{}
	headers.Add("Authorization", "Bearer "+os.Getenv("TMDB_API_READ_TOKEN"))
	return headers
}

func doMovieSearch(
	movieSearchRequest *http.Request,
) (models.TMDBMovieResult, error) {
	client := &http.Client{}
	response, err := client.Do(movieSearchRequest)
	if err != nil {
		return models.TMDBMovieResult{}, err
	}

	return decodeMovieSearchResponse(response)
}

func decodeMovieSearchResponse(
	response *http.Response,
) (models.TMDBMovieResult, error) {
	var movieSearchResult models.TMDBMovieResult
	err := json.NewDecoder(response.Body).Decode(&movieSearchResult)
	if err != nil {
		return models.TMDBMovieResult{}, err
	}

	return movieSearchResult, nil
}
