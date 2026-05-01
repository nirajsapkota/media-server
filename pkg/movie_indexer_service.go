package service

import (
	"errors"
	"os"
	"path/filepath"
	"slices"
)

type Movie struct {
	FullPath string
	Title    string
	Year     string
}

type MovieIndexerService struct {
	parser *MovieFileNameParser
}

func NewMovieLibraryScannerService(
	movieFileNameParser *MovieFileNameParser,
) *MovieIndexerService {
	return &MovieIndexerService{
		parser: movieFileNameParser,
	}
}

func (m *MovieIndexerService) Scan(
	path string,
) ([]Movie, error) {
	directories, err := m.getMovieDirectories(path)
	if err != nil {
		return nil, err
	}
	return m.getMoviesFromDirectories(path, directories)
}

func (m *MovieIndexerService) getMovieDirectories(
	path string,
) ([]os.DirEntry, error) {
	dirEntries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	var directories []os.DirEntry
	for _, dirEntry := range dirEntries {
		if dirEntry.IsDir() {
			directories = append(directories, dirEntry)
		}
	}
	return directories, nil
}

func (m *MovieIndexerService) getMoviesFromDirectories(
	path string,
	dirEntries []os.DirEntry,
) ([]Movie, error) {
	var moviesWithBasicInfo []Movie

	for _, dirEntry := range dirEntries {
		movieFile, err := m.getFirstMediaFile(path, dirEntry)
		if err != nil {
			if errors.Is(err, ErrNoMediaFileFound) {
				continue
			}
			return nil, err
		}

		movieFileName := movieFile.Name()
		parsedMovieFileName, err := m.parser.Parse(movieFileName)
		if err != nil {
			if errors.Is(err, ErrParsingFileName) {
				continue
			}
			return nil, err
		}

		moviesWithBasicInfo = append(
			moviesWithBasicInfo,
			Movie{
				FullPath: filepath.Join(path, dirEntry.Name(), movieFileName),
				Title:    parsedMovieFileName.Title,
				Year:     parsedMovieFileName.Year,
			},
		)
	}

	return moviesWithBasicInfo, nil
}

func (m *MovieIndexerService) getFirstMediaFile(
	path string,
	directory os.DirEntry,
) (os.DirEntry, error) {
	dirEntries, err := os.ReadDir(filepath.Join(
		path,
		directory.Name(),
	))
	if err != nil {
		return nil, err
	}
	for _, dirEntry := range dirEntries {
		if isFile(dirEntry) && isSupportedFileType(dirEntry) {
			return dirEntry, nil
		}
	}
	return nil, ErrNoMediaFileFound
}

func isFile(
	entry os.DirEntry,
) bool {
	return entry.Type().IsRegular()
}

func isSupportedFileType(
	entry os.DirEntry,
) bool {
	supportedExtensions := []string{".mp4", ".mov", ".mkv", ".avi"}
	return slices.Contains(supportedExtensions, filepath.Ext(entry.Name()))
}
