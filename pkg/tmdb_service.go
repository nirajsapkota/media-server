package service

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"golang.org/x/time/rate"
	"nsapkota.dev/media-server/pkg/dependencies"
	"nsapkota.dev/media-server/pkg/models"
)

const (
	cachePath = ".cache/tmdb/"
)

var (
	ErrNoQueryResults     = errors.New("query returned no results")
	ErrParsingReleaseDate = errors.New("error parsing release date")
)

type TMDBService struct {
	rateLimiter *rate.Limiter
	httpClient  *dependencies.HTTPClientImpl[models.TMDBMovieResult]
}

func NewTMDBService(
	rateLimiter *rate.Limiter,
	httpClient *dependencies.HTTPClientImpl[models.TMDBMovieResult],
) *TMDBService {
	return &TMDBService{
		rateLimiter: rateLimiter,
		httpClient:  httpClient,
	}
}

func (t *TMDBService) GetMovie(
	ctx context.Context,
	name string,
	year string,
) (*models.TMDBMovieDetail, error) {
	res, err := readCache(name, year)
	if err != nil {
		if !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}

		err := t.rateLimiter.Wait(ctx)
		if err != nil {
			return nil, err
		}

		req, err := t.createReq(name, year)
		if err != nil {
			return nil, err
		}

		movie, err := t.getMovie(req, year)
		if err != nil {
			return nil, err
		}

		err = writeCache(name, year, movie)
		if err != nil {
			return nil, err
		}

		return movie, nil
	}
	return res, nil
}

func readCache(
	name string,
	year string,
) (*models.TMDBMovieDetail, error) {
	bytes, err := os.ReadFile(filepath.Join(
		cachePath,
		createCacheKey(name, year),
	))
	if err != nil {
		return nil, err
	}
	var movie models.TMDBMovieDetail
	if err := json.Unmarshal(bytes, &movie); err != nil {
		return nil, err
	}
	return &movie, nil
}

func writeCache(
	name string,
	year string,
	data *models.TMDBMovieDetail,
) error {
	bytes, err := json.Marshal(data)
	if err != nil {
		return err
	}
	err = os.MkdirAll(cachePath, 0755)
	if err != nil {
		return err
	}
	return os.WriteFile(
		filepath.Join(cachePath, createCacheKey(name, year)),
		bytes,
		0644,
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

func (t *TMDBService) createReq(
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
	req.URL.RawQuery = t.createReqParams(name, year)
	req.Header = t.createReqHeaders()
	return req, err
}

func (t *TMDBService) getMovie(
	req *http.Request,
	year string,
) (*models.TMDBMovieDetail, error) {
	res, err := t.httpClient.Get(req)
	if err != nil {
		return nil, err
	}
	if len(res.Results) == 0 {
		return nil, ErrNoQueryResults
	}
	return findBestMatch(year, res.Results)
}

func findBestMatch(
	year string,
	results []models.TMDBMovieDetail,
) (*models.TMDBMovieDetail, error) {
	slices.SortFunc(results, func(a, b models.TMDBMovieDetail) int {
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
			return nil, err
		}
		if releaseYear == year {
			return &result, nil
		}
	}
	return &results[0], nil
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

func (t *TMDBService) createReqParams(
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

func (t *TMDBService) createReqHeaders() http.Header {
	headers := http.Header{}
	headers.Add("Authorization", "Bearer "+os.Getenv("TMDB_API_READ_TOKEN"))
	return headers
}
