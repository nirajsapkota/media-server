package mocks

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

type FilesystemClient struct {
	files  map[string][]byte
	errors map[string]error
}

func NewFilesystemClient() *FilesystemClient {
	return &FilesystemClient{
		files:  make(map[string][]byte),
		errors: make(map[string]error),
	}
}

func (f *FilesystemClient) ListDirs(
	path string,
) ([]string, error) {
	err, ok := f.errors[path]
	if ok {
		return nil, err
	}

	directories := []string{}
	for filePath := range f.files {
		if !strings.HasPrefix(filePath, path+"/") {
			continue
		}
		relativePath := strings.TrimPrefix(filePath, path+"/")
		parts := strings.Split(relativePath, "/")
		if len(parts) == 2 {
			directories = append(directories, parts[0])
		}
	}

	return directories, nil
}

func (f *FilesystemClient) SetListDirsErr(
	path string,
	err error,
) {
	f.errors[path] = err
}

func (f *FilesystemClient) ListFiles(
	path string,
) ([]string, error) {
	err, ok := f.errors[path]
	if ok {
		return nil, err
	}

	files := []string{}
	for filePath := range f.files {
		if filepath.Dir(filePath) == path {
			files = append(files, filepath.Base(filePath))
		}
	}
	return files, nil
}

func (f *FilesystemClient) SetListFilesErr(
	path string,
	err error,
) {
	f.errors[path] = err
}

func (f *FilesystemClient) ReadFile(
	path string,
) ([]byte, error) {
	bytes, ok := f.files[path]
	if !ok {
		return nil, os.ErrNotExist
	}
	return bytes, nil
}

func (f *FilesystemClient) WriteFile(
	path string,
	data []byte,
) error {
	f.files[path] = data
	return nil
}

func (f *FilesystemClient) PutFile(
	path string,
) {
	f.files[path] = nil
}

func (f *FilesystemClient) GetFile(
	path string,
) []byte {
	bytes, ok := f.files[path]
	if !ok {
		panic(fmt.Sprintf("file %q not found", path))
	}
	return bytes
}
