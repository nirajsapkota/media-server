package movie

import (
	"context"
	"fmt"
	"os"
	"os/exec"

	"nsapkota.dev/media-server/internal/models"
)

type MovieService struct {
	movieCatalog *MovieCatalog
}

func NewMovieService(
	movieCatalog *MovieCatalog,
) *MovieService {
	return &MovieService{
		movieCatalog: movieCatalog,
	}
}

func (m *MovieService) GetMovies(
	ctx context.Context,
) ([]models.MovieDTO, error) {
	var result []models.MovieDTO
	for _, movie := range m.movieCatalog.List() {
		result = append(result, m.enrichedMovieToMovieDTO(movie))
	}
	return result, nil
}

func (m *MovieService) GetMovieByID(
	ctx context.Context,
	id int32,
) (models.MovieDTO, error) {
	movie, err := m.movieCatalog.GetByID(id)
	if err != nil {
		return models.MovieDTO{}, err
	}
	return m.enrichedMovieToMovieDTO(movie), nil
}

func (m *MovieService) StartHLS(
	ctx context.Context,
	id int32,
) (string, error) {
	movie, err := m.movieCatalog.GetByID(id)
	if err != nil {
		return "", ErrRequestedMediaNotFound
	}

	dir := fmt.Sprintf(".tmp/hls/%d", id)
	file := fmt.Sprintf("%s/stream.m3u8", dir)
	if _, err := os.Stat(file); err == nil {
		return file, nil
	}

	if err := os.MkdirAll(dir, 0755); err != nil {
		return "", err
	}

	cmd := exec.Command(
		"ffmpeg",
		"-i", movie.IndexedMovie.AbsolutePath,
		"-c:v", "copy",
		"-c:a", "copy",
		"-f", "hls",
		"-hls_time", "4",
		"-hls_list_size", "0",
		"-hls_segment_filename", dir+"/%d.ts",
		file,
	)

	go cmd.Run()
	return file, nil
}

func (m *MovieService) GetHLSSegment(
	ctx context.Context,
	id int32,
	segment string,
) string {
	return fmt.Sprintf(".tmp/hls/%d/%s", id, segment)
}

func (m *MovieService) enrichedMovieToMovieDTO(
	resolvedMovie models.EnrichedMovie,
) models.MovieDTO {
	return models.MovieDTO{
		PosterPath:       resolvedMovie.TMDBMovie.PosterPath,
		Overview:         resolvedMovie.TMDBMovie.Overview,
		ReleaseDate:      resolvedMovie.TMDBMovie.ReleaseDate,
		Genres:           resolvedMovie.Genres,
		ID:               resolvedMovie.TMDBMovie.ID,
		OriginalTitle:    resolvedMovie.TMDBMovie.OriginalTitle,
		OriginalLanguage: resolvedMovie.TMDBMovie.OriginalLanguage,
		Title:            resolvedMovie.TMDBMovie.Title,
		BackdropPath:     resolvedMovie.TMDBMovie.BackdropPath,
		Popularity:       resolvedMovie.TMDBMovie.Popularity,
		VoteCount:        resolvedMovie.TMDBMovie.VoteCount,
		Vote:             resolvedMovie.TMDBMovie.Vote,
		VoteAverage:      resolvedMovie.TMDBMovie.VoteAverage,
	}
}
