package service

import (
	"golang.org/x/time/rate"
	"nsapkota.dev/media-server/pkg/dependencies"
	"nsapkota.dev/media-server/pkg/models"
)

type MediaServerDependencies struct {
	movieClient *dependencies.HTTPClientImpl[models.TMDBMovieResult]
	genreClient *dependencies.HTTPClientImpl[models.TMDBGenreResult]
}

func CreateProductionMediaServer(
	pathToMediaServerConfig string,
) (*MediaServer, error) {
	d := createMediaServerDependencies()
	return createMediaServer(pathToMediaServerConfig, d)
}

func createMediaServerDependencies() *MediaServerDependencies {
	return &MediaServerDependencies{
		movieClient: dependencies.NewHTTPClient[models.TMDBMovieResult](),
		genreClient: dependencies.NewHTTPClient[models.TMDBGenreResult](),
	}
}

func createMediaServer(
	pathToMediaServerConfig string,
	d *MediaServerDependencies,
) (*MediaServer, error) {
	mediaConfig, err := NewMediaConfigLoader(pathToMediaServerConfig).Load()
	if err != nil {
		return nil, err
	}

	rateLimiter := rate.NewLimiter(rate.Limit(25), 50)
	tmdbService := NewTMDBService(rateLimiter, d.movieClient)
	movieGenreService := NewMovieGenreService(d.genreClient)
	movieFileParser := NewMovieFileParser()
	movieLibraryService := NewMovieLibraryScannerService(movieFileParser)
	movieService := NewMovieService(mediaConfig.MovieDirectory, movieLibraryService, movieGenreService, tmdbService)
	return NewMediaServer(movieService), nil

}
