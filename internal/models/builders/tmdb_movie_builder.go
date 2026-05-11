package builders

import "nsapkota.dev/media-server/internal/models"

type TMDBMovieBuilder struct {
	instance models.TMDBMovie
}

func NewTMDBMovieBuilder() TMDBMovieBuilder {
	return TMDBMovieBuilder{
		instance: models.TMDBMovie{
			PosterPath:       "default-poster-path",
			Adult:            false,
			Overview:         "default-overview",
			ReleaseDate:      "2000-00-00",
			GenreIDs:         nil,
			ID:               1,
			OriginalTitle:    "default-original-title",
			OriginalLanguage: "default-original-language",
			Title:            "default-title",
			BackdropPath:     "default-backdrop-path",
			Popularity:       0.0,
			VoteCount:        0.0,
			Vote:             false,
			VoteAverage:      0.0,
		},
	}
}

func (t TMDBMovieBuilder) WithPosterPath(
	posterPath string,
) TMDBMovieBuilder {
	t.instance.PosterPath = posterPath
	return t
}

func (t TMDBMovieBuilder) WithAdult(
	adult bool,
) TMDBMovieBuilder {
	t.instance.Adult = adult
	return t
}

func (t TMDBMovieBuilder) WithOverview(
	overview string,
) TMDBMovieBuilder {
	t.instance.Overview = overview
	return t
}

func (t TMDBMovieBuilder) WithReleaseDate(
	releaseDate string,
) TMDBMovieBuilder {
	t.instance.ReleaseDate = releaseDate
	return t
}

func (t TMDBMovieBuilder) WithGenreIDs(
	genreIDs []int32,
) TMDBMovieBuilder {
	t.instance.GenreIDs = genreIDs
	return t
}

func (t TMDBMovieBuilder) WithID(
	id int32,
) TMDBMovieBuilder {
	t.instance.ID = id
	return t
}

func (t TMDBMovieBuilder) WithOriginalTitle(
	originalTitle string,
) TMDBMovieBuilder {
	t.instance.OriginalTitle = originalTitle
	return t
}

func (t TMDBMovieBuilder) WithOriginalLanguage(
	originalLanguage string,
) TMDBMovieBuilder {
	t.instance.OriginalLanguage = originalLanguage
	return t
}

func (t TMDBMovieBuilder) WithTitle(
	title string,
) TMDBMovieBuilder {
	t.instance.Title = title
	return t
}

func (t TMDBMovieBuilder) WithBackdropPath(
	backdropPath string,
) TMDBMovieBuilder {
	t.instance.BackdropPath = backdropPath
	return t
}

func (t TMDBMovieBuilder) WithPopularity(
	popularity float32,
) TMDBMovieBuilder {
	t.instance.Popularity = popularity
	return t
}

func (t TMDBMovieBuilder) WithVoteCount(
	voteCount int32,
) TMDBMovieBuilder {
	t.instance.VoteCount = voteCount
	return t
}

func (t TMDBMovieBuilder) WithVote(
	vote bool,
) TMDBMovieBuilder {
	t.instance.Vote = vote
	return t
}

func (t TMDBMovieBuilder) WithVoteAverage(
	voteAverage float32,
) TMDBMovieBuilder {
	t.instance.VoteAverage = voteAverage
	return t
}

func (t TMDBMovieBuilder) Build() models.TMDBMovie {
	return t.instance
}
