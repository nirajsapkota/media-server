package models

type TMDBGenreResult struct {
	Genres []TMDBGenre `json:"genres,omitempty"`
}

type TMDBGenre struct {
	ID   int32  `json:"id,omitempty"`
	Name string `json:"name"`
}
