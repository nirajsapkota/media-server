package service

import (
	"context"

	"golang.org/x/time/rate"
	"nsapkota.dev/media-server/internal/dependencies"
	"nsapkota.dev/media-server/internal/movie"
)

type MediaServerDependencies struct {
	movieLibraryReader dependencies.MovieLibraryReader
	movieCacheStore    dependencies.MovieCacheStore
	tmdbMovieClient    dependencies.TMDBMovieClient
	tmdbGenreClient    dependencies.TMDBGenreClient
}

func CreateProductionMediaServer(
	ctx context.Context,
	movieDirectory string,
) (*MediaServer, error) {
	mediaServerDependencies := createMediaServerDependencies()
	return createMediaServer(ctx, mediaServerDependencies, movieDirectory)
}

func createMediaServerDependencies() *MediaServerDependencies {
	filesystemClient := dependencies.NewFilesystemClientImpl()
	return &MediaServerDependencies{
		movieLibraryReader: filesystemClient,
		movieCacheStore:    filesystemClient,
		tmdbMovieClient:    dependencies.NewTMDBMovieClientImpl(),
		tmdbGenreClient:    dependencies.NewTMDBGenreClientImpl(),
	}
}

func createMediaServer(
	ctx context.Context,
	mediaServerDependencies *MediaServerDependencies,
	movieDirectory string,
) (*MediaServer, error) {
	movieService, err := createMovieService(ctx, mediaServerDependencies, movieDirectory)
	if err != nil {
		return nil, err
	}
	return NewMediaServer(movieService), nil
}

func createMovieService(
	ctx context.Context,
	mediaServerDependencies *MediaServerDependencies,
	movieDirectory string,
) (*movie.MovieService, error) {
	tmdbGenreClient, err := movie.NewTMDBGenreService(mediaServerDependencies.tmdbGenreClient)
	if err != nil {
		return nil, err
	}
	movieFileNameParser := movie.NewMovieFileParser()
	movieIndexer := movie.NewMovieIndexer(mediaServerDependencies.movieLibraryReader, movieFileNameParser)
	tmdbMovieClientRateLimiter := rate.NewLimiter(rate.Limit(25), 50)
	tmdbMovieClient := movie.NewTMDBMovieService(tmdbMovieClientRateLimiter, mediaServerDependencies.tmdbMovieClient)
	cachingTMDBMovieClient := movie.NewCachingTMDBMovieClient(mediaServerDependencies.movieCacheStore, tmdbMovieClient)
	movieEnricher := movie.NewMovieEnricher(cachingTMDBMovieClient, tmdbGenreClient)
	movieCatalog, err := movie.NewMovieCatalog(ctx, movieDirectory, movieIndexer, movieEnricher)
	if err != nil {
		return nil, err
	}
	return movie.NewMovieService(movieCatalog), nil
}
