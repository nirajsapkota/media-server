package service

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"

	"nsapkota.dev/media-server/pkg/models"
)

var (
	ErrNoMediaFileFound = errors.New("no movie found")
)

type MovieWithDetail struct {
	movie  Movie
	detail models.TMDBMovieDetail
	genres []string
}

type MovieServiceResult struct {
	PosterPath       string   `json:"poster_path,omitempty"`
	Overview         string   `json:"overview,omitempty"`
	ReleaseDate      string   `json:"release_date,omitempty"`
	Genres           []string `json:"genres,omitempty"`
	ID               int32    `json:"id,omitempty"`
	OriginalTitle    string   `json:"original_title,omitempty"`
	OriginalLanguage string   `json:"original_language,omitempty"`
	Title            string   `json:"title,omitempty"`
	BackdropPath     string   `json:"backdrop_path,omitempty"`
	Popularity       float32  `json:"popularity,omitempty"`
	VoteCount        int32    `json:"vote_count,omitempty"`
	Vote             bool     `json:"vote,omitempty"`
	VoteAverage      float32  `json:"vote_average,omitempty"`
}

type MovieService struct {
	directory           string
	movieIndexerService *MovieIndexerService
	movieGenreService   *MovieGenreService
	tmdbService         *TMDBService
	movies              []MovieWithDetail
	movieByID           map[int32]MovieWithDetail
}

func NewMovieService(
	directory string,
	movieIndexerService *MovieIndexerService,
	movieGenreService *MovieGenreService,
	tmdbService *TMDBService,
) *MovieService {
	return &MovieService{
		directory:           directory,
		movieIndexerService: movieIndexerService,
		movieGenreService:   movieGenreService,
		tmdbService:         tmdbService,
		movieByID:           make(map[int32]MovieWithDetail),
	}
}

func (m *MovieService) Init(
	ctx context.Context,
) error {
	if err := m.movieGenreService.Init(); err != nil {
		return err
	}

	movies, err := m.movieIndexerService.Scan(m.directory)
	if err != nil {
		return err
	}

	moviesWithDetail, err := m.getMoviesWithDetail(ctx, movies)
	if err != nil {
		return err
	}

	m.storeInMemory(moviesWithDetail)
	return nil
}

func (m *MovieService) GetMovies(
	ctx context.Context,
) ([]MovieServiceResult, error) {
	if len(m.movies) == 0 {
		return nil, errors.New("still loading")
	}

	var result []MovieServiceResult
	for _, movie := range m.movies {
		result = append(result, m.movieWithDetailToMovieServiceResult(movie))
	}

	return result, nil
}

func (m *MovieService) GetMovieByID(
	ctx context.Context,
	id int32,
) (MovieServiceResult, error) {
	if len(m.movies) == 0 {
		return MovieServiceResult{}, errors.New("still loading")
	}

	movie, ok := m.movieByID[id]
	if !ok {
		return MovieServiceResult{}, errors.New("movie not found")
	}

	return m.movieWithDetailToMovieServiceResult(movie), nil
}

func (m *MovieService) GetStreamCmd(
	ctx context.Context,
	id int32,
) (*exec.Cmd, error) {
	if len(m.movies) == 0 {
		return nil, errors.New("still loading")
	}

	movie, ok := m.movieByID[id]
	if !ok {
		return nil, errors.New("movie not found")
	}

	return exec.Command(
		"ffmpeg",
		"-i", movie.movie.FullPath,
		"-c:v", "copy",
		"-c:a", "copy",
		"-f", "mp4",
		"-movflags", "frag_keyframe+empty_moov",
		"pipe:1",
	), nil
}

func (m *MovieService) StartHLS(
	ctx context.Context,
	id int32,
) (string, error) {
	if len(m.movies) == 0 {
		return "", errors.New("still loading")
	}

	movie, ok := m.movieByID[id]
	if !ok {
		return "", errors.New("movie not found")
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
		"-i", movie.movie.FullPath,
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

func (m *MovieService) getMoviesWithDetail(
	ctx context.Context,
	movies []Movie,
) ([]MovieWithDetail, error) {
	var result []MovieWithDetail
	for _, movie := range movies {
		movieWithDetail, err := m.getMovieWithDetail(ctx, movie)
		if err != nil {
			if errors.Is(err, ErrNoQueryResults) {
				continue
			}
			return nil, err
		}
		result = append(result, movieWithDetail)
	}
	return result, nil
}

func (m *MovieService) getMovieWithDetail(
	ctx context.Context,
	movie Movie,
) (MovieWithDetail, error) {
	movieDetail, err := m.tmdbService.GetMovie(
		ctx,
		movie.Title,
		movie.Year,
	)
	if err != nil {
		return MovieWithDetail{}, err
	}
	genres, err := m.genreIDsToGenres(movieDetail.GenreIDs)
	if err != nil {
		return MovieWithDetail{}, err
	}
	return MovieWithDetail{
		movie:  movie,
		detail: *movieDetail,
		genres: genres,
	}, nil
}

func (m *MovieService) genreIDsToGenres(
	genreIDs []int32,
) ([]string, error) {
	var genres []string
	for _, genreID := range genreIDs {
		genre, err := m.movieGenreService.GetByID(genreID)
		if err != nil {
			return nil, err
		}
		genres = append(genres, genre)
	}
	return genres, nil
}

func (m *MovieService) storeInMemory(
	moviesWithDetail []MovieWithDetail,
) {
	m.movies = moviesWithDetail
	for _, movie := range moviesWithDetail {
		m.movieByID[movie.detail.ID] = movie
	}
}

func (m *MovieService) movieWithDetailToMovieServiceResult(
	movieWithDetail MovieWithDetail,
) MovieServiceResult {
	return MovieServiceResult{
		PosterPath:       movieWithDetail.detail.PosterPath,
		Overview:         movieWithDetail.detail.Overview,
		ReleaseDate:      movieWithDetail.detail.ReleaseDate,
		Genres:           movieWithDetail.genres,
		ID:               movieWithDetail.detail.ID,
		OriginalTitle:    movieWithDetail.detail.OriginalTitle,
		OriginalLanguage: movieWithDetail.detail.OriginalLanguage,
		Title:            movieWithDetail.detail.Title,
		BackdropPath:     movieWithDetail.detail.BackdropPath,
		Popularity:       movieWithDetail.detail.Popularity,
		VoteCount:        movieWithDetail.detail.VoteCount,
		Vote:             movieWithDetail.detail.Vote,
		VoteAverage:      movieWithDetail.detail.VoteAverage,
	}
}
