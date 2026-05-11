package service

import (
	"context"

	"nsapkota.dev/media-server/internal/dependencies/mocks"
)

type mockDependencies struct {
	mockFilesystemClient *mocks.FilesystemClient
	mockTMDBMovieClient  *mocks.TMDBMovieClient
	mockTMDBGenreClient  *mocks.TMDBGenreClient
}

type testFixture struct {
	ctx context.Context
	*mockDependencies
}

func newTestFixture() *testFixture {
	ctx := context.Background()

	mockDependencies := createMockDependencies()
	return &testFixture{
		ctx:              ctx,
		mockDependencies: mockDependencies,
	}
}

func createMockDependencies() *mockDependencies {
	return &mockDependencies{
		mockFilesystemClient: mocks.NewFilesystemClient(),
		mockTMDBMovieClient:  mocks.NewTMDBMovieClient(),
		mockTMDBGenreClient:  mocks.NewTMDBGenreClient(),
	}
}
