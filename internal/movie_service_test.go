package service

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/stretchr/testify/suite"
	"nsapkota.dev/media-server/internal/models"
	"nsapkota.dev/media-server/internal/models/builders"
	"nsapkota.dev/media-server/internal/movie"
)

type MovieServiceTestSuite struct {
	suite.Suite
	*testFixture
}

func TestMovieServiceTestSuite(t *testing.T) {
	suite.Run(t, new(MovieServiceTestSuite))
}

func (s *MovieServiceTestSuite) SetupTest() {
	s.testFixture = newTestFixture()
}

func (s *MovieServiceTestSuite) invokeGetMovies(
	movieLibraryDirectory string,
) ([]models.MovieDTO, error) {
	movieService, err := s.createMovieServiceWithMockDeps(movieLibraryDirectory)
	if err != nil {
		return nil, err
	}
	return movieService.GetMovies(context.Background())
}

func (s *MovieServiceTestSuite) invokeGetMovieByID(
	movieLibraryDirectory string,
	id int32,
) (models.MovieDTO, error) {
	movieService, err := s.createMovieServiceWithMockDeps(movieLibraryDirectory)
	if err != nil {
		return models.MovieDTO{}, err
	}
	return movieService.GetMovieByID(context.Background(), id)
}

func (s *MovieServiceTestSuite) createMovieServiceWithMockDeps(
	movieLibraryDirectory string,
) (*movie.MovieService, error) {
	return createMovieService(s.ctx, &MediaServerDependencies{
		movieLibraryReader: s.mockFilesystemClient,
		movieCacheStore:    s.mockFilesystemClient,
		tmdbMovieClient:    s.mockTMDBMovieClient,
		tmdbGenreClient:    s.mockTMDBGenreClient,
	}, movieLibraryDirectory)
}

func (s *MovieServiceTestSuite) TestCreateMovieServiceReturnsErrorWhenListDirsFails() {
	listDirsErr := errors.New("list dirs err")
	s.mockFilesystemClient.SetListDirsErr("movies", listDirsErr)

	_, err := s.createMovieServiceWithMockDeps("movies")
	s.Require().Error(err)
	s.Require().ErrorIs(err, listDirsErr)
}

func (s *MovieServiceTestSuite) TestCreateMovieServiceReturnsErrorWhenListFilesFails() {
	listFilesErr := errors.New("list files err")
	s.mockFilesystemClient.PutFile("movies/Movie (2000)/Movie (2000).mov")
	s.mockFilesystemClient.SetListFilesErr("movies/Movie (2000)", listFilesErr)

	_, err := s.createMovieServiceWithMockDeps("movies")
	s.Require().Error(err)
	s.Require().ErrorIs(err, listFilesErr)
}

func (s *MovieServiceTestSuite) TestCreateMovieServiceReturnsErrorWhenTMDBSearchFails() {
	tmdbSearchErr := errors.New("tmdb search failed")
	s.mockFilesystemClient.PutFile("movies/Movie (2000)/Movie (2000).mov")
	s.mockTMDBMovieClient.SetSearchError("Movie", "2000", tmdbSearchErr)

	_, err := s.createMovieServiceWithMockDeps("movies")
	s.Require().Error(err)
	s.Require().ErrorIs(err, tmdbSearchErr)
}

func (s *MovieServiceTestSuite) TestCreateMovieServiceReturnsErrorWhenTMDBResultReleaseDateCannotBeParsed() {
	s.mockFilesystemClient.PutFile("movies/Movie (2000)/Movie (2000).mov")
	s.mockTMDBMovieClient.SetSearchResponse("Movie", "2000", models.TMDBMovieResult{
		Results: []models.TMDBMovie{
			builders.NewTMDBMovieBuilder().
				WithReleaseDate("20000101").
				Build(),
		},
	})

	_, err := s.createMovieServiceWithMockDeps("movies")
	s.Require().Error(err)
	s.Require().ErrorIs(err, movie.ErrParsingReleaseDate)
}

func (s *MovieServiceTestSuite) TestCreateMovieServiceWritesTMDBSearchResultToCacheAfterCacheMiss() {
	expectedMovie := builders.NewTMDBMovieBuilder().
		WithOriginalTitle("Movie To Cache").
		WithReleaseDate("2000-03-04").
		Build()
	s.mockFilesystemClient.PutFile("movies/Movie (2000)/Movie (2000).mov")
	s.mockTMDBMovieClient.SetSearchResponse("Movie", "2000", models.TMDBMovieResult{
		Results: []models.TMDBMovie{expectedMovie},
	})

	_, err := s.createMovieServiceWithMockDeps("movies")
	s.Require().NoError(err)

	var cachedMovie models.TMDBMovie
	err = json.Unmarshal(s.mockFilesystemClient.GetFile(".cache/tmdb/Movie (2000).json"), &cachedMovie)
	s.Require().NoError(err)
	s.Equal(expectedMovie, cachedMovie)
}

func (s *MovieServiceTestSuite) TestCreateMovieServiceReturnsErrorWhenCachedTMDBSearchResultCannotBeDecoded() {
	s.mockFilesystemClient.PutFile("movies/Movie (2000)/Movie (2000).mov")
	s.Require().NoError(s.mockFilesystemClient.WriteFile(".cache/tmdb/Movie (2000).json", []byte("not-json")))

	_, err := s.createMovieServiceWithMockDeps("movies")
	s.Require().Error(err)
	s.Require().ErrorContains(err, "cache decode failed")
}

func (s *MovieServiceTestSuite) TestCreateMovieServiceReturnsErrorWhenResolvedGenreIDIsUnknown() {
	s.mockFilesystemClient.PutFile("movies/Movie (2000)/Movie (2000).mov")
	s.mockTMDBMovieClient.SetSearchResponse("Movie", "2000", models.TMDBMovieResult{
		Results: []models.TMDBMovie{
			builders.NewTMDBMovieBuilder().
				WithGenreIDs([]int32{99}).
				Build(),
		},
	})

	_, err := s.createMovieServiceWithMockDeps("movies")
	s.Require().Error(err)
	s.Require().ErrorIs(err, movie.ErrUnknownGenre)
}

func (s *MovieServiceTestSuite) TestGetMoviesReturnsEmptyListWhenLibraryContainsNoMovieDirectories() {
	s.mockFilesystemClient.PutFile("movies")

	movies, err := s.invokeGetMovies("movies")
	s.Require().NoError(err)
	s.Require().Empty(movies)
}

func (s *MovieServiceTestSuite) TestGetMoviesIgnoresFilesInMovieLibraryRootDirectory() {
	s.mockFilesystemClient.PutFile("movies/Movie (2000).mov")

	movies, err := s.invokeGetMovies("movies")
	s.Require().NoError(err)
	s.Require().Empty(movies)
}

func (s *MovieServiceTestSuite) TestGetMoviesSkipsSubdirectoryWhenSupportedMediaFilenameCannotBeParsed() {
	s.mockFilesystemClient.PutFile("movies/Movie (2000)/Unparseable Since Missing Year.mov")

	movies, err := s.invokeGetMovies("movies")
	s.Require().NoError(err)
	s.Require().Empty(err, movies)
}

func (s *MovieServiceTestSuite) TestGetMoviesSkipsSubdirectoryWhenItContainsNoSupportedMediaFiles() {
	s.mockFilesystemClient.PutFile("movies/Movie (2000)/Movie (2000).wmv")

	movies, err := s.invokeGetMovies("movies")
	s.Require().NoError(err)
	s.Require().Empty(err, movies)
}

func (s *MovieServiceTestSuite) TestGetMoviesIncludesMovieWhenSubdirectoryContainsMP4File() {
	s.mockFilesystemClient.PutFile("movies/Movie (2000)/Movie (2000).mp4")
	s.mockTMDBMovieClient.SetSearchResponse("Movie", "2000", models.TMDBMovieResult{
		Results: []models.TMDBMovie{
			builders.NewTMDBMovieBuilder().
				WithOriginalTitle("Movie 2000").
				Build(),
		},
	})

	movies, err := s.invokeGetMovies("movies")

	s.Require().NoError(err)
	s.Equal([]models.MovieDTO{builders.NewMovieDTOBuilder().WithOriginalTitle("Movie 2000").Build()}, movies)
}

func (s *MovieServiceTestSuite) TestGetMoviesIncludesMovieWhenSubdirectoryContainsMOVFile() {
	s.mockFilesystemClient.PutFile("movies/Movie (2000)/Movie (2000).mov")
	s.mockTMDBMovieClient.SetSearchResponse("Movie", "2000", models.TMDBMovieResult{
		Results: []models.TMDBMovie{
			builders.NewTMDBMovieBuilder().
				WithOriginalTitle("Movie 2000").
				Build(),
		},
	})

	movies, err := s.invokeGetMovies("movies")

	s.Require().NoError(err)
	s.Equal([]models.MovieDTO{
		builders.NewMovieDTOBuilder().
			WithOriginalTitle("Movie 2000").
			Build(),
	}, movies)
}

func (s *MovieServiceTestSuite) TestGetMoviesIncludesMovieWhenSubdirectoryContainsMKVFile() {
	s.mockFilesystemClient.PutFile("movies/Movie (2000)/Movie (2000).mkv")
	s.mockTMDBMovieClient.SetSearchResponse("Movie", "2000", models.TMDBMovieResult{
		Results: []models.TMDBMovie{
			builders.NewTMDBMovieBuilder().
				WithOriginalTitle("Movie 2000").
				Build(),
		},
	})

	movies, err := s.invokeGetMovies("movies")

	s.Require().NoError(err)
	s.Equal([]models.MovieDTO{
		builders.NewMovieDTOBuilder().
			WithOriginalTitle("Movie 2000").
			Build(),
	}, movies)
}

func (s *MovieServiceTestSuite) TestGetMoviesIncludesMovieWhenSubdirectoryContainsAVIFile() {
	s.mockFilesystemClient.PutFile("movies/Movie (2000)/Movie (2000).avi")
	s.mockTMDBMovieClient.SetSearchResponse("Movie", "2000", models.TMDBMovieResult{
		Results: []models.TMDBMovie{
			builders.NewTMDBMovieBuilder().
				WithOriginalTitle("Movie 2000").
				Build(),
		},
	})

	movies, err := s.invokeGetMovies("movies")

	s.Require().NoError(err)
	s.Equal([]models.MovieDTO{
		builders.NewMovieDTOBuilder().
			WithOriginalTitle("Movie 2000").
			Build(),
	}, movies)
}

func (s *MovieServiceTestSuite) TestGetMoviesIgnoresNestedDirectoriesInsideMovieSubdirectories() {
	s.mockFilesystemClient.PutFile("movies/Movie (2000)/Movie (2000).mov")
	s.mockFilesystemClient.PutFile("movies/Movie (2000)/Featurettes/Behind The Scenes.mov")
	s.mockTMDBMovieClient.SetSearchResponse("Movie", "2000", models.TMDBMovieResult{
		Results: []models.TMDBMovie{
			builders.NewTMDBMovieBuilder().
				WithOriginalTitle("Movie 2000").
				Build(),
		},
	})

	movies, err := s.invokeGetMovies("movies")

	s.Require().NoError(err)
	s.Equal([]models.MovieDTO{builders.NewMovieDTOBuilder().WithOriginalTitle("Movie 2000").Build()}, movies)
}

func (s *MovieServiceTestSuite) TestGetMoviesSkipsMovieWhenTMDBSearchReturnsNoResults() {
	s.mockFilesystemClient.PutFile("movies/Movie (2000)/Movie (2000).mov")

	movies, err := s.invokeGetMovies("movies")
	s.Require().NoError(err)
	s.Require().Empty(err, movies)
}

func (s *MovieServiceTestSuite) TestGetMoviesIncludesMovieWhenTMDBSearchReturnsMatch() {
	s.mockFilesystemClient.PutFile("movies/Movie (2000)/Movie (2000).mov")
	s.mockTMDBMovieClient.SetSearchResponse("Movie", "2000", models.TMDBMovieResult{
		Results: []models.TMDBMovie{
			builders.NewTMDBMovieBuilder().
				WithPosterPath("poster-path").
				WithOverview("overview").
				WithReleaseDate("2000-10-12").
				WithID(42).
				WithOriginalTitle("original-title").
				WithOriginalLanguage("en").
				WithTitle("title").
				WithBackdropPath("backdrop-path").
				WithPopularity(12.5).
				WithVoteCount(88).
				WithVote(true).
				WithVoteAverage(7.8).
				Build(),
		},
	})

	movies, err := s.invokeGetMovies("movies")
	s.Require().NoError(err)
	s.Equal([]models.MovieDTO{
		builders.NewMovieDTOBuilder().
			WithPosterPath("poster-path").
			WithOverview("overview").
			WithReleaseDate("2000-10-12").
			WithID(42).
			WithOriginalTitle("original-title").
			WithOriginalLanguage("en").
			WithTitle("title").
			WithBackdropPath("backdrop-path").
			WithPopularity(12.5).
			WithVoteCount(88).
			WithVote(true).
			WithVoteAverage(7.8).
			Build(),
	}, movies)
}

func (s *MovieServiceTestSuite) TestGetMoviesPrefersMostPopularTMDBResultWhenNoReleaseYearMatches() {
	s.mockFilesystemClient.PutFile("movies/Movie (2000)/Movie (2000).mov")
	s.mockTMDBMovieClient.SetSearchResponse("Movie", "2000", models.TMDBMovieResult{
		Results: []models.TMDBMovie{
			builders.NewTMDBMovieBuilder().
				WithOriginalTitle("Less Popular").
				WithReleaseDate("1999-01-01").
				WithPopularity(1.0).
				Build(),
			builders.NewTMDBMovieBuilder().
				WithOriginalTitle("Most Popular").
				WithReleaseDate("2001-01-01").
				WithPopularity(9.0).
				Build(),
		},
	})

	movies, err := s.invokeGetMovies("movies")
	s.Require().NoError(err)
	s.Equal([]models.MovieDTO{
		builders.NewMovieDTOBuilder().
			WithOriginalTitle("Most Popular").
			WithReleaseDate("2001-01-01").
			WithPopularity(9.0).
			Build(),
	}, movies)
}

func (s *MovieServiceTestSuite) TestGetMoviesPrefersReleaseYearMatchOverMorePopularTMDBResults() {
	s.mockFilesystemClient.PutFile("movies/Movie (2000)/Movie (2000).mov")
	s.mockTMDBMovieClient.SetSearchResponse("Movie", "2000", models.TMDBMovieResult{
		Results: []models.TMDBMovie{
			builders.NewTMDBMovieBuilder().
				WithOriginalTitle("More Popular Wrong Year").
				WithReleaseDate("1999-01-01").
				WithPopularity(100.0).
				Build(),
			builders.NewTMDBMovieBuilder().
				WithOriginalTitle("Year Match").
				WithReleaseDate("2000-01-01").
				WithPopularity(1.0).
				Build(),
		},
	})

	movies, err := s.invokeGetMovies("movies")
	s.Require().NoError(err)
	s.Equal([]models.MovieDTO{
		builders.NewMovieDTOBuilder().
			WithOriginalTitle("Year Match").
			WithReleaseDate("2000-01-01").
			WithPopularity(1.0).
			Build(),
	}, movies)
}

func (s *MovieServiceTestSuite) TestGetMoviesResolvesGenreNamesForMatchedMovie() {
	s.mockFilesystemClient.PutFile("movies/Movie (2000)/Movie (2000).mov")
	s.mockTMDBGenreClient.SetGenres(models.TMDBGenreResult{
		Genres: []models.TMDBGenre{
			{ID: 1, Name: "Action"},
			{ID: 2, Name: "Comedy"},
		},
	})
	s.mockTMDBMovieClient.SetSearchResponse("Movie", "2000", models.TMDBMovieResult{
		Results: []models.TMDBMovie{
			builders.NewTMDBMovieBuilder().
				WithGenreIDs([]int32{1, 2}).
				Build(),
		},
	})

	movies, err := s.invokeGetMovies("movies")
	s.Require().NoError(err)
	s.Equal([]models.MovieDTO{
		builders.NewMovieDTOBuilder().
			WithGenres([]string{"Action", "Comedy"}).
			Build(),
	}, movies)
}

func (s *MovieServiceTestSuite) TestGetMoviesUsesCachedTMDBSearchResultWhenAvailable() {
	s.mockFilesystemClient.PutFile("movies/Movie (2000)/Movie (2000).mov")
	cachedMovie := builders.NewTMDBMovieBuilder().
		WithOriginalTitle("Cached Movie").
		WithReleaseDate("2000-02-03").
		Build()
	cachedMovieBytes, err := json.Marshal(cachedMovie)
	s.Require().NoError(err)
	s.Require().NoError(s.mockFilesystemClient.WriteFile(".cache/tmdb/Movie (2000).json", cachedMovieBytes))

	movies, err := s.invokeGetMovies("movies")
	s.Require().NoError(err)
	s.Equal([]models.MovieDTO{
		builders.NewMovieDTOBuilder().
			WithOriginalTitle("Cached Movie").
			WithReleaseDate("2000-02-03").
			Build(),
	}, movies)
}

func (s *MovieServiceTestSuite) TestGetMovieByIDReturnsRequestedMovieWhenIDExists() {
	s.mockFilesystemClient.PutFile("movies/Movie (2000)/Movie (2000).mov")
	s.mockTMDBMovieClient.SetSearchResponse("Movie", "2000", models.TMDBMovieResult{
		Results: []models.TMDBMovie{
			builders.NewTMDBMovieBuilder().
				WithID(42).
				WithOriginalTitle("Movie 2000").
				Build(),
		},
	})

	movie, err := s.invokeGetMovieByID("movies", 42)
	s.Require().NoError(err)
	s.Equal(
		builders.NewMovieDTOBuilder().
			WithID(42).
			WithOriginalTitle("Movie 2000").
			Build(),
		movie,
	)
}

func (s *MovieServiceTestSuite) TestGetMovieByIDReturnsNotFoundWhenIDDoesNotExist() {
	_, err := s.invokeGetMovieByID("movies", 42)
	s.Require().Error(err)
	s.Require().ErrorIs(err, movie.ErrRequestedMediaNotFound)
}
