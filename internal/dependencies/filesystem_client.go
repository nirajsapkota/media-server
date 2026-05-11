package dependencies

import (
	"os"
	"path/filepath"
)

type MovieLibraryReader interface {
	ListDirs(path string) ([]string, error)

	ListFiles(path string) ([]string, error)
}

type MovieCacheStore interface {
	ReadFile(path string) ([]byte, error)

	WriteFile(path string, data []byte) error
}

type FilesystemClientImpl struct{}

func NewFilesystemClientImpl() *FilesystemClientImpl {
	return &FilesystemClientImpl{}
}

func (f *FilesystemClientImpl) ListDirs(
	path string,
) ([]string, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	directories := []string{}
	for _, entry := range entries {
		if entry.IsDir() {
			directories = append(directories, entry.Name())
		}
	}
	return directories, nil
}

func (f *FilesystemClientImpl) ListFiles(
	path string,
) ([]string, error) {
	entries, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}

	files := []string{}
	for _, entry := range entries {
		if entry.Type().IsRegular() {
			files = append(files, entry.Name())
		}
	}
	return files, nil
}

func (f *FilesystemClientImpl) ReadFile(
	path string,
) ([]byte, error) {
	return os.ReadFile(path)
}

func (f *FilesystemClientImpl) WriteFile(
	path string,
	data []byte,
) error {
	err := os.MkdirAll(filepath.Dir(path), 0755)
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}
