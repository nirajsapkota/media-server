package movie

import (
	"errors"
	"path/filepath"
	"slices"

	"nsapkota.dev/media-server/internal/dependencies"
	"nsapkota.dev/media-server/internal/models"
)

var (
	ErrNoMediaFileFound = errors.New("no movie found")
)

type MovieIndexer struct {
	movieLibraryReader dependencies.MovieLibraryReader
	movieFileParser    *MovieFileParser
}

func NewMovieIndexer(
	movieLibraryReader dependencies.MovieLibraryReader,
	movieFileParser *MovieFileParser,
) *MovieIndexer {
	return &MovieIndexer{
		movieLibraryReader: movieLibraryReader,
		movieFileParser:    movieFileParser,
	}
}

func (m *MovieIndexer) Index(
	movieLibraryDirectory string,
) ([]models.IndexedMovie, error) {
	movieLibrarySubdirectories, err := m.getSubdirectories(movieLibraryDirectory)
	if err != nil {
		return nil, err
	}
	return m.getMoviesFromSubdirectories(movieLibraryDirectory, movieLibrarySubdirectories)
}

func (m *MovieIndexer) getSubdirectories(
	movieLibraryDirectory string,
) ([]string, error) {
	return m.movieLibraryReader.ListDirs(movieLibraryDirectory)
}

func (m *MovieIndexer) getMoviesFromSubdirectories(
	movieLibraryDirectory string,
	movieLibrarySubdirectories []string,
) ([]models.IndexedMovie, error) {
	var indexedMovies []models.IndexedMovie

	for _, subdirectory := range movieLibrarySubdirectories {
		subdirectoryPath := filepath.Join(movieLibraryDirectory, subdirectory)
		movieFileName, err := m.getFirstMediaFile(subdirectoryPath)
		if err != nil {
			if errors.Is(err, ErrNoMediaFileFound) {
				continue
			}
			return nil, err
		}

		parsedMovieFileName, err := m.movieFileParser.Parse(movieFileName)
		if err != nil {
			if errors.Is(err, ErrParsingFileName) {
				continue
			}
			return nil, err
		}

		indexedMovies = append(indexedMovies, models.IndexedMovie{
			AbsolutePath: filepath.Join(subdirectoryPath, movieFileName),
			Title:        parsedMovieFileName.Title,
			Year:         parsedMovieFileName.Year,
		})
	}

	return indexedMovies, nil
}

func (m *MovieIndexer) getFirstMediaFile(
	path string,
) (string, error) {
	files, err := m.movieLibraryReader.ListFiles(path)
	if err != nil {
		return "", err
	}
	for _, file := range files {
		if isSupportedFileType(file) {
			return file, nil
		}
	}
	return "", ErrNoMediaFileFound
}

func isSupportedFileType(
	fileName string,
) bool {
	supportedExtensions := []string{".mp4", ".mov", ".mkv", ".avi"}
	return slices.Contains(supportedExtensions, filepath.Ext(fileName))
}
