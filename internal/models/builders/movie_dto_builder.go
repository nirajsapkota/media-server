package builders

import "nsapkota.dev/media-server/internal/models"

type MovieDTOBuilder struct {
	instance models.MovieDTO
}

func NewMovieDTOBuilder() MovieDTOBuilder {
	return MovieDTOBuilder{
		instance: models.MovieDTO{
			PosterPath:       "default-poster-path",
			Overview:         "default-overview",
			ReleaseDate:      "2000-00-00",
			Genres:           nil,
			ID:               1,
			OriginalTitle:    "default-original-title",
			OriginalLanguage: "default-original-language",
			Title:            "default-title",
			BackdropPath:     "default-backdrop-path",
			Popularity:       0.0,
			VoteCount:        0,
			Vote:             false,
			VoteAverage:      0.0,
		},
	}
}

func (m MovieDTOBuilder) WithPosterPath(
	posterPath string,
) MovieDTOBuilder {
	m.instance.PosterPath = posterPath
	return m
}

func (m MovieDTOBuilder) WithOverview(
	overview string,
) MovieDTOBuilder {
	m.instance.Overview = overview
	return m
}

func (m MovieDTOBuilder) WithReleaseDate(
	releaseDate string,
) MovieDTOBuilder {
	m.instance.ReleaseDate = releaseDate
	return m
}

func (m MovieDTOBuilder) WithGenres(
	genres []string,
) MovieDTOBuilder {
	m.instance.Genres = genres
	return m
}

func (m MovieDTOBuilder) WithID(
	id int32,
) MovieDTOBuilder {
	m.instance.ID = id
	return m
}

func (m MovieDTOBuilder) WithOriginalTitle(
	originalTitle string,
) MovieDTOBuilder {
	m.instance.OriginalTitle = originalTitle
	return m
}

func (m MovieDTOBuilder) WithOriginalLanguage(
	originalLanguage string,
) MovieDTOBuilder {
	m.instance.OriginalLanguage = originalLanguage
	return m
}

func (m MovieDTOBuilder) WithTitle(
	title string,
) MovieDTOBuilder {
	m.instance.Title = title
	return m
}

func (m MovieDTOBuilder) WithBackdropPath(
	backdropPath string,
) MovieDTOBuilder {
	m.instance.BackdropPath = backdropPath
	return m
}

func (m MovieDTOBuilder) WithPopularity(
	popularity float32,
) MovieDTOBuilder {
	m.instance.Popularity = popularity
	return m
}

func (m MovieDTOBuilder) WithVoteCount(
	voteCount int32,
) MovieDTOBuilder {
	m.instance.VoteCount = voteCount
	return m
}

func (m MovieDTOBuilder) WithVote(
	vote bool,
) MovieDTOBuilder {
	m.instance.Vote = vote
	return m
}

func (m MovieDTOBuilder) WithVoteAverage(
	voteAverage float32,
) MovieDTOBuilder {
	m.instance.VoteAverage = voteAverage
	return m
}

func (m MovieDTOBuilder) Build() models.MovieDTO {
	return m.instance
}
