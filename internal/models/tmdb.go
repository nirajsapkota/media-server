package models

type TMDBMovieResult struct {
	Page    int32       `json:"page"`
	Results []TMDBMovie `json:"results"`
}

type TMDBMovie struct {
	PosterPath       string  `json:"poster_path,omitempty"`
	Adult            bool    `json:"adult,omitempty"`
	Overview         string  `json:"overview,omitempty"`
	ReleaseDate      string  `json:"release_date,omitempty"`
	GenreIDs         []int32 `json:"genre_ids,omitempty"`
	ID               int32   `json:"id,omitempty"`
	OriginalTitle    string  `json:"original_title,omitempty"`
	OriginalLanguage string  `json:"original_language,omitempty"`
	Title            string  `json:"title,omitempty"`
	BackdropPath     string  `json:"backdrop_path,omitempty"`
	Popularity       float32 `json:"popularity,omitempty"`
	VoteCount        int32   `json:"vote_count,omitempty"`
	Vote             bool    `json:"vote,omitempty"`
	VoteAverage      float32 `json:"vote_average,omitempty"`
}

type TMDBGenreResult struct {
	Genres []TMDBGenre `json:"genres,omitempty"`
}

type TMDBGenre struct {
	ID   int32  `json:"id,omitempty"`
	Name string `json:"name"`
}
